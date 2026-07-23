package apis

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"tfjl-h5/constants"
	"tfjl-h5/core"
	"tfjl-h5/db"
	"tfjl-h5/iface"
	"tfjl-h5/models"
	"tfjl-h5/net"
	"tfjl-h5/protocols"
	staticdata "tfjl-h5/taskdata"
	"time"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	taskOK             int32 = 0
	taskInvalid        int32 = 1
	taskAlreadyClaimed int32 = 2
)

var defaultRandTasks = map[string]int32{"1": 64003, "2": 66001, "3": 68002}

func ensureRoleTaskData(roleID int64) (models.RoleTaskMeta, error) {
	today := time.Now().Format("2006-01-02")
	meta, needsDailyReset, err := db.DbManager.EnsureRoleTaskMeta(roleID, today, defaultRandTasks)
	if err != nil {
		return meta, err
	}
	if needsDailyReset {
		var resetIDs []int32
		for _, task := range staticdata.AllTasks() {
			if task.GroupType == 2 || task.GroupType == 3 {
				resetIDs = append(resetIDs, task.ID)
			}
		}
		if err := db.DbManager.ResetRoleTasks(roleID, resetIDs); err != nil {
			return meta, err
		}
		meta, err = db.DbManager.ResetRoleTaskMetaDay(roleID, today)
		if err != nil {
			return meta, err
		}
	}

	count, err := db.DbManager.CountRoleTasks(roleID)
	if err != nil {
		return meta, err
	}
	if count == 0 {
		for _, task := range staticdata.AllTasks() {
			if task.Init {
				if _, err := db.DbManager.EnsureRoleTask(roleID, task.ID); err != nil {
					return meta, err
				}
			}
		}
	}
	for _, taskID := range meta.RandTasks {
		if _, err := db.DbManager.EnsureRoleTask(roleID, taskID); err != nil {
			return meta, err
		}
	}
	return meta, nil
}

func roleTaskExtra(meta models.RoleTaskMeta) protocols.T_Task_Extra_Data {
	extra := protocols.T_Task_Extra_Data{
		TaskGroup:       map[int32]protocols.T_Task_Group_Data{},
		RandTask:        map[int32]protocols.T_Task_Rand_Task_Data{},
		RandTaskHistory: []protocols.T_Task_Rand_History_Data{},
	}
	for slot, taskID := range meta.RandTasks {
		index, err := strconv.ParseInt(slot, 10, 32)
		if err == nil {
			extra.RandTask[int32(index)] = protocols.T_Task_Rand_Task_Data{TaskID: taskID}
		}
	}
	for key, claimed := range meta.ClaimedBoxes {
		if !claimed {
			continue
		}
		parts := strings.Split(key, "_")
		if len(parts) != 2 {
			continue
		}
		groupValue, groupErr := strconv.ParseInt(parts[0], 10, 32)
		boxValue, boxErr := strconv.ParseInt(parts[1], 10, 32)
		if groupErr != nil || boxErr != nil {
			continue
		}
		groupType, boxID := int32(groupValue), int32(boxValue)
		group := extra.TaskGroup[groupType]
		if group.Boxs == nil {
			group.Boxs = map[int32]protocols.T_Task_Box_Data{}
		}
		group.Boxs[boxID] = protocols.T_Task_Box_Data{BTake: true}
		extra.TaskGroup[groupType] = group
	}
	return extra
}

func playerForTask(request iface.IRequest) (*core.Player, bool) {
	roleID, err := request.GetConnection().GetProperty("roleID")
	if err != nil {
		logrus.Error("task roleID: ", err)
		return nil, false
	}
	player := core.WorldMgrObj.GetPlayerByPID(roleID.(int64))
	if player == nil {
		logrus.Error("task player is offline: ", roleID)
		return nil, false
	}
	return player, true
}

func sendTaskSync(request iface.IRequest, tasks ...protocols.T_Role_SingleTask) {
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynTaskData,
		(&protocols.S_Role_SynTaskData{ChangeTask: tasks}).Encode())
}

func updateTaskProgress(roleID int64, taskID, count int32, additive bool) (protocols.T_Role_SingleTask, error) {
	config, ok := staticdata.TaskByID(taskID)
	if !ok || count <= 0 {
		return protocols.T_Role_SingleTask{}, errors.New("invalid task progress")
	}
	if additive {
		if config.Type != 2 && config.Type != 3 {
			return protocols.T_Role_SingleTask{}, errors.New("task does not accept client increments")
		}
		return db.DbManager.AddRoleTaskCount(roleID, taskID, count, config.FinishCount)
	}
	if config.Type != 2 {
		return protocols.T_Role_SingleTask{}, errors.New("task does not accept client updates")
	}
	return db.DbManager.SetRoleTaskCountAtLeast(roleID, taskID, count, config.FinishCount)
}

type RoleClientTaskAddCountRouter struct{ net.BaseRouter }

func (p *RoleClientTaskAddCountRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	var message protocols.C_Role_ClientTaskAddCount
	response := protocols.S_Role_ClientTaskAddCount{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = taskInvalid
	} else if task, err := updateTaskProgress(player.PID, message.TaskID, message.Count, true); err != nil {
		response.Errorcode = taskInvalid
		logrus.Warn("add task progress: ", err)
	} else {
		sendTaskSync(request, task)
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_ClientTaskAddCount, response.Encode())
}

type RoleClientTaskUpdateCountRouter struct{ net.BaseRouter }

func (p *RoleClientTaskUpdateCountRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	var message protocols.C_Role_ClientTaskUpdateCount
	response := protocols.S_Role_ClientTaskUpdateCount{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = taskInvalid
	} else if task, err := updateTaskProgress(player.PID, message.TaskID, message.Count, false); err != nil {
		response.Errorcode = taskInvalid
		logrus.Warn("update task progress: ", err)
	} else {
		sendTaskSync(request, task)
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_ClientTaskUpdateCount, response.Encode())
}

type RoleTakeTaskRouter struct{ net.BaseRouter }

func (p *RoleTakeTaskRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	var message protocols.C_Role_TakeTask
	response := protocols.S_Role_TakeTask{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTask, response.Encode())
		return
	}
	response.TaskID = message.TaskID
	config, exists := staticdata.TaskByID(message.TaskID)
	if !exists || config.PrizeID == 0 || config.FinishCount <= 0 {
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTask, response.Encode())
		return
	}
	if _, err := ensureRoleTaskData(player.PID); err != nil {
		logrus.Error("ensure tasks before claim: ", err)
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTask, response.Encode())
		return
	}
	refreshConditionTask(player, config)
	claimed, err := db.DbManager.ClaimRoleTask(player.PID, message.TaskID, config.FinishCount)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			current := db.DbManager.FindRoleTaskItemByTaskID(player.PID, message.TaskID)
			if current.TaskState == 1 {
				response.Errorcode = taskAlreadyClaimed
			} else {
				response.Errorcode = taskInvalid
			}
		} else {
			logrus.Error("claim task: ", err)
			response.Errorcode = taskInvalid
		}
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTask, response.Encode())
		return
	}

	rewardIDs := []int32{config.PrizeID}
	if message.IsExtra && config.ExtraPrizeID != 0 {
		rewardIDs = append(rewardIDs, config.ExtraPrizeID)
	}
	changedItems, prizes, err := grantConfiguredDrops(player.PID, rewardIDs...)
	if err != nil {
		logrus.Error("grant task rewards: ", err)
		_ = db.DbManager.RestoreRoleTask(player.PID, message.TaskID)
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTask, response.Encode())
		return
	}
	response.Errorcode = taskOK
	response.Prize = prizes
	changedTasks := []protocols.T_Role_SingleTask{claimed}
	for _, nextTaskID := range config.NextTask {
		nextTask, nextErr := db.DbManager.EnsureRoleTask(player.PID, nextTaskID)
		if nextErr != nil {
			logrus.Error("create next task: ", nextErr)
			continue
		}
		if nextConfig, ok := staticdata.TaskByID(nextTaskID); ok && nextConfig.Type == 27 {
			refreshConditionTask(player, nextConfig)
			nextTask = db.DbManager.FindRoleTaskItemByTaskID(player.PID, nextTaskID)
		}
		changedTasks = append(changedTasks, nextTask)
	}
	if len(changedItems) > 0 {
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynItemData,
			(&protocols.S_Role_SynItemData{ChangeItem: changedItems}).Encode())
	}
	sendTaskSync(request, changedTasks...)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTask, response.Encode())
}

func refreshConditionTask(player *core.Player, config staticdata.Task) {
	var count int32
	switch config.Type {
	case 4, 5:
		count = db.DbManager.FindRoleBagItemByItemID(player.PID, config.FinishParams[0]).ItemNum
	case 7:
		var items []protocols.T_Role_Item
		if err := db.DbManager.FindRoleBagItemsByType(player.PID, config.FinishParams[0], &items); err == nil {
			for _, item := range items {
				if config.FinishParams[3] == 0 || item.ItemLevel >= config.FinishParams[3] {
					count++
				}
			}
		}
	case 35:
		count = player.Level
	case 27:
		count = db.DbManager.FindRoleAttrValueItemByAttrID(player.PID, constants.ROLE_ATTR_MAX_SCORE).Value
	default:
		return
	}
	_, _ = db.DbManager.SetRoleTaskCountAtLeast(player.PID, config.ID, count, config.FinishCount)
}

func refreshScoreAchievementTasks(player *core.Player, tasks []protocols.T_Role_SingleTask) {
	maxScore := db.DbManager.FindRoleAttrValueItemByAttrID(player.PID, constants.ROLE_ATTR_MAX_SCORE).Value
	for index, task := range tasks {
		config, ok := staticdata.TaskByID(task.TaskID)
		if !ok || config.Type != 27 || task.TaskState != 0 {
			continue
		}
		updated, err := db.DbManager.SetRoleTaskCountAtLeast(player.PID, task.TaskID, maxScore, config.FinishCount)
		if err == nil {
			tasks[index] = updated
		}
	}
}

type RoleGetItemNumRouter struct{ net.BaseRouter }

func (p *RoleGetItemNumRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	var message protocols.C_Role_Get_Item_Num
	response := protocols.S_Role_Get_Item_Num{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = taskInvalid
	} else {
		response.ItemID = message.ItemID
		response.ItemNum = db.DbManager.FindRoleBagItemByItemID(player.PID, message.ItemID).ItemNum
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_Get_Item_Num, response.Encode())
}

type RoleClientTaskAddAdvertRouter struct{ net.BaseRouter }

func (p *RoleClientTaskAddAdvertRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	var message protocols.C_Role_ClientTaskAddAdvert
	response := protocols.S_Role_ClientTaskAddAdvert{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil || message.AdvertID <= 0 {
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_ClientTaskAddAdvert, response.Encode())
		return
	}
	if _, err := ensureRoleTaskData(player.PID); err != nil {
		logrus.Error("ensure tasks before advert: ", err)
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_ClientTaskAddAdvert, response.Encode())
		return
	}
	var changed []protocols.T_Role_SingleTask
	for _, config := range staticdata.AllTasks() {
		if config.Type != 3 || config.FinishParams[0] != message.AdvertID {
			continue
		}
		current := db.DbManager.FindRoleTaskItemByTaskID(player.PID, config.ID)
		if current.TaskID == 0 || current.TaskState != 0 {
			continue
		}
		updated, err := db.DbManager.AddRoleTaskCount(player.PID, config.ID, 1, config.FinishCount)
		if err == nil {
			changed = append(changed, updated)
		}
	}
	if len(changed) > 0 {
		sendTaskSync(request, changed...)
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_ClientTaskAddAdvert, response.Encode())
}

type RoleAddFightCooperationNumRouter struct{ net.BaseRouter }

func (p *RoleAddFightCooperationNumRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	response := protocols.S_Role_Add_Fight_Cooperation_Num{}
	if _, err := db.DbManager.AddRoleCooperationAdvertCount(player.PID, 3); err != nil {
		if err != mongo.ErrNoDocuments {
			logrus.Error("add cooperation advert count: ", err)
		}
		response.Errorcode = taskInvalid
	} else {
		information := roleInformationForSync(player)
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynRoleInformationData, information.Encode())
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_Add_Fight_Cooperation_Num, response.Encode())
}

func grantConfiguredDrops(roleID int64, dropIDs ...int32) ([]protocols.T_Role_Item, []protocols.T_Reward, error) {
	var changed []protocols.T_Role_Item
	var prizes []protocols.T_Reward
	for _, dropID := range dropIDs {
		rewards, err := staticdata.ResolveDrop(dropID)
		if err != nil {
			return changed, prizes, err
		}
		for _, reward := range rewards {
			items, err := db.DbManager.AwardConfiguredItem(roleID, reward.ItemID, reward.ItemType, reward.ItemNum)
			if err != nil {
				return changed, prizes, err
			}
			changed = append(changed, items...)
			prizes = append(prizes, protocols.T_Reward{DropType: reward.ItemType, DropID: reward.ItemID, DropNum: reward.ItemNum})
		}
	}
	return changed, prizes, nil
}

type RoleTakeTaskBoxRouter struct{ net.BaseRouter }

func (p *RoleTakeTaskBoxRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	var message protocols.C_Role_TakeTaskBox
	response := protocols.S_Role_TakeTaskBox{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTaskBox, response.Encode())
		return
	}
	response.GroupType, response.BoxID = message.GroupType, message.BoxID
	box, exists := staticdata.BoxByID(message.GroupType, message.BoxID)
	if !exists {
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTaskBox, response.Encode())
		return
	}
	meta, err := ensureRoleTaskData(player.PID)
	if err != nil {
		logrus.Error("ensure tasks before box: ", err)
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTaskBox, response.Encode())
		return
	}
	key := fmt.Sprintf("%d_%d", message.GroupType, message.BoxID)
	if meta.ClaimedBoxes[key] || !validNextTaskBox(meta, message.GroupType, message.BoxID) {
		response.Errorcode = taskAlreadyClaimed
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTaskBox, response.Encode())
		return
	}
	meta, err = db.DbManager.ClaimRoleTaskBox(player.PID, key)
	if err != nil {
		response.Errorcode = taskAlreadyClaimed
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTaskBox, response.Encode())
		return
	}
	changedItems, prizes, err := grantConfiguredDrops(player.PID, box.PrizeID)
	if err != nil {
		logrus.Error("grant task box: ", err)
		_ = db.DbManager.RestoreRoleTaskBox(player.PID, key)
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTaskBox, response.Encode())
		return
	}
	response.Prize = prizes
	if len(changedItems) > 0 {
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynItemData,
			(&protocols.S_Role_SynItemData{ChangeItem: changedItems}).Encode())
	}
	taskExtra := roleTaskExtra(meta)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynTaskExtraData, taskExtra.Encode())
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_TakeTaskBox, response.Encode())
}

func validNextTaskBox(meta models.RoleTaskMeta, groupType, boxID int32) bool {
	claimed := int32(0)
	prefix := strconv.FormatInt(int64(groupType), 10) + "_"
	for key, value := range meta.ClaimedBoxes {
		if value && strings.HasPrefix(key, prefix) {
			claimed++
		}
	}
	return boxID == claimed+1
}

// updateFightTasks advances the task types whose authoritative values are
// available in the fight result submitted by the client.
func updateFightTasks(roleID int64, report protocols.T_Fight_Detail_Info) []protocols.T_Role_SingleTask {
	detail, ok := report.FightRoleInfo[roleID]
	if !ok {
		return nil
	}
	buildCount := int32(0)
	for _, hero := range detail.Heros {
		for _, level := range hero.MixLevel {
			buildCount += level.BuildNum
		}
	}
	var changed []protocols.T_Role_SingleTask
	for _, config := range staticdata.AllTasks() {
		current := db.DbManager.FindRoleTaskItemByTaskID(roleID, config.ID)
		if current.TaskID == 0 || current.TaskState != 0 {
			continue
		}
		var amount int32
		switch config.Type {
		case 13:
			if config.FinishParams[0] == report.FightType && (config.FinishParams[1] == 0 || report.IsWin) {
				amount = 1
			}
		case 16:
			amount = buildCount
		case 21:
			if config.FinishParams[0] == 0 || config.FinishParams[0] == report.FightType {
				amount = detail.Round
			}
		}
		if amount <= 0 {
			continue
		}
		updated, err := db.DbManager.AddRoleTaskCount(roleID, config.ID, amount, config.FinishCount)
		if err == nil {
			changed = append(changed, updated)
		}
	}
	return changed
}
