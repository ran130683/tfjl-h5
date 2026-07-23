package apis

import (
	"bytes"
	"tfjl-h5/constants"
	"tfjl-h5/core"
	"tfjl-h5/db"
	"tfjl-h5/iface"
	"tfjl-h5/models"
	"tfjl-h5/net"
	"tfjl-h5/protocols"
	staticdata "tfjl-h5/taskdata"

	"github.com/sirupsen/logrus"
)

const battlePassCurrencyItemID = int32(1006)

func seasonDataForSync(roleID int64) protocols.T_SeasonData {
	season := legendSeasonForSync(roleID)

	var foreverPrizes []models.RoleSeasonForeverScorePrize
	if err := db.DbManager.FindRoleSeasonForeverScorePrizeByRoleID(roleID, &foreverPrizes); err != nil {
		logrus.Error("FindRoleSeasonForeverScorePrizeByRoleID err:", err)
	}
	season.ForeverScorePrize = make(map[int32]protocols.T_SeasonForeverScorePrizeData, len(foreverPrizes))
	for _, prize := range foreverPrizes {
		season.ForeverScorePrize[prize.ID] = protocols.T_SeasonForeverScorePrizeData{
			IsPrize: prize.IsPrize,
			IsExtra: prize.IsExtra,
		}
	}

	var scorePrizes []models.RoleSeasonScorePrize
	if err := db.DbManager.FindRoleSeasonScorePrizeByRoleID(roleID, &scorePrizes); err != nil {
		logrus.Error("FindRoleSeasonScorePrizeByRoleID err:", err)
	}
	season.ScorePrize = make(map[int32]protocols.T_SeasonScorePrizeData, len(scorePrizes))
	for _, prize := range scorePrizes {
		season.ScorePrize[prize.ID] = protocols.T_SeasonScorePrizeData{
			IsPrize: prize.IsPrize,
			IsExtra: prize.IsExtra,
		}
	}

	return protocols.T_SeasonData{
		Entity: map[int32]protocols.T_SeasonEntityData{0: season},
		Last:   map[int32]protocols.T_SeasonLastData{},
	}
}

func legendDataForSync(roleID int64) protocols.T_Role_LegendData {
	data := protocols.T_Role_LegendData{
		ChapterInfoMap: map[int32]int32{
			0: 0, 50: 0, 100: 0, 200: 0, 300: 0, 400: 0, 500: 0, 600: 0,
			800: 0, 1000: 0, 1200: 0, 1600: 0, 2000: 0, 2500: 0, 2800: 0,
			3000: 0, 4000: 0, 5000: 0, 6000: 0, 8000: 0, 10000: 0, 12000: 0,
			14000: 0, 16000: 0, 18000: 0, 20000: 0, 22000: 0,
		},
	}
	var claimed []models.RoleLegendReward
	if err := db.DbManager.FindRoleLegendRewardsByRoleID(roleID, &claimed); err != nil {
		logrus.Error("FindRoleLegendRewardsByRoleID err:", err)
		return data
	}
	for _, reward := range claimed {
		if reward.SeasonID == currentLegendSeasonID && reward.IsPrize {
			data.ChapterInfoMap[reward.CupNum] = 1
		}
	}
	return data
}

func syncSeasonData(request iface.IRequest, roleID int64) {
	response := protocols.S_Role_SynSeasonData{
		SeasonData: seasonDataForSync(roleID),
		LegendData: legendDataForSync(roleID),
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynSeasonData, response.Encode())
}

func grantItemInfos(roleID int64, infos []staticdata.ItemInfo) ([]protocols.T_Role_Item, []protocols.T_Reward, error) {
	rewards, err := staticdata.ResolveItemInfos(infos)
	if err != nil {
		return nil, nil, err
	}
	changed := make([]protocols.T_Role_Item, 0, len(rewards))
	prizes := make([]protocols.T_Reward, 0, len(rewards))
	for _, reward := range rewards {
		items, err := db.DbManager.AwardConfiguredItem(roleID, reward.ItemID, reward.ItemType, reward.ItemNum)
		if err != nil {
			return changed, prizes, err
		}
		changed = append(changed, items...)
		prizes = append(prizes, protocols.T_Reward{DropType: reward.ItemType, DropID: reward.ItemID, DropNum: reward.ItemNum})
	}
	return changed, prizes, nil
}

func battlePassItemsWithSelection(player *core.Player, items []staticdata.ItemInfo) []staticdata.ItemInfo {
	selectedPurple := db.DbManager.FindRoleAttrValueItemByAttrID(player.PID, constants.ROLE_ATTR_BATTLEPASS_SELECT).Value
	selectedGold := db.DbManager.FindRoleAttrValueItemByAttrID(player.PID, constants.ROLE_ATTR_BATTLEPASS_SELECT_GOLD).Value
	resolved := make([]staticdata.ItemInfo, 0, len(items))
	for _, item := range items {
		detail, ok := staticdata.ItemDetailByID(item.ItemID)
		if ok && detail.Type == 2 && detail.Quality == 3 && selectedPurple > 0 {
			item.ItemID = selectedPurple
		}
		if ok && detail.Type == 2 && detail.Quality == 4 && selectedGold > 0 {
			item.ItemID = selectedGold
		}
		resolved = append(resolved, item)
	}
	return resolved
}

func seasonPrizeClaimed(roleID int64, prizeID int32, extra bool) bool {
	if extra {
		var prizes []models.RoleSeasonScorePrize
		if err := db.DbManager.FindRoleSeasonScorePrizeByRoleID(roleID, &prizes); err != nil {
			return false
		}
		for _, prize := range prizes {
			if prize.ID == prizeID && prize.IsPrize {
				return true
			}
		}
		return false
	}
	var prizes []models.RoleSeasonForeverScorePrize
	if err := db.DbManager.FindRoleSeasonForeverScorePrizeByRoleID(roleID, &prizes); err != nil {
		return false
	}
	for _, prize := range prizes {
		if prize.ID == prizeID && prize.IsPrize {
			return true
		}
	}
	return false
}

func markSeasonPrizeClaimed(roleID int64, prizeID int32, extra bool) error {
	if extra {
		_, err := db.DbManager.UpsertRoleSeasonScorePrize(models.RoleSeasonScorePrize{
			RoleID:  roleID,
			ID:      prizeID,
			IsPrize: true,
			IsExtra: true,
		})
		return err
	}
	_, err := db.DbManager.UpsertRoleSeasonForeverScorePrize(models.RoleSeasonForeverScorePrize{
		RoleID:  roleID,
		ID:      prizeID,
		IsPrize: true,
		IsExtra: false,
	})
	return err
}

type RoleSeasonReceiveForeverScorePrizeRouter struct{ net.BaseRouter }

func (p *RoleSeasonReceiveForeverScorePrizeRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	var message protocols.C_Role_SeasonReceiveForeverScorePrize
	response := protocols.S_Role_SeasonReceiveForeverScorePrize{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SeasonReceiveForeverScorePrize, response.Encode())
		return
	}
	response.PrizeID = message.PrizeID
	response.IsExtra = message.IsExtra
	if seasonPrizeClaimed(player.PID, message.PrizeID, false) {
		response.Errorcode = taskAlreadyClaimed
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SeasonReceiveForeverScorePrize, response.Encode())
		return
	}
	if err := markSeasonPrizeClaimed(player.PID, message.PrizeID, false); err != nil {
		logrus.Error("claim forever season prize: ", err)
		response.Errorcode = taskInvalid
	} else {
		response.Errorcode = taskOK
		syncSeasonData(request, player.PID)
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SeasonReceiveForeverScorePrize, response.Encode())
}

type RoleSeasonReceiveScorePrizeRouter struct{ net.BaseRouter }

func (p *RoleSeasonReceiveScorePrizeRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	var message protocols.C_Role_SeasonReceiveScorePrize
	response := protocols.S_Role_SeasonReceiveScorePrize{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SeasonReceiveScorePrize, response.Encode())
		return
	}
	response.PrizeID = message.PrizeID
	response.IsExtra = message.IsExtra
	if seasonPrizeClaimed(player.PID, message.PrizeID, true) {
		response.Errorcode = taskAlreadyClaimed
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SeasonReceiveScorePrize, response.Encode())
		return
	}
	if err := markSeasonPrizeClaimed(player.PID, message.PrizeID, true); err != nil {
		logrus.Error("claim score season prize: ", err)
		response.Errorcode = taskInvalid
	} else {
		response.Errorcode = taskOK
		syncSeasonData(request, player.PID)
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SeasonReceiveScorePrize, response.Encode())
}

type RoleBattlePassSelectRouter struct{ net.BaseRouter }

func (p *RoleBattlePassSelectRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	var message protocols.C_ROle_BattlePass_Select
	response := protocols.S_ROle_BattlePass_Select{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_BattlePass_Select, response.Encode())
		return
	}
	detail, exists := staticdata.ItemDetailByID(message.SelectID)
	if !exists || detail.Type != 2 {
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_BattlePass_Select, response.Encode())
		return
	}
	attrID := int32(constants.ROLE_ATTR_BATTLEPASS_SELECT)
	if detail.Quality == 4 {
		attrID = constants.ROLE_ATTR_BATTLEPASS_SELECT_GOLD
	}
	if _, err := db.DbManager.UpsertRoleAttrValueByAttrID(player.PID, attrID, message.SelectID); err != nil {
		logrus.Error("select battle pass hero: ", err)
		response.Errorcode = taskInvalid
	} else {
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynRoleAttrValue,
			(&protocols.S_Role_SynRoleAttrValue{Index: attrID, Value: message.SelectID}).Encode())
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_BattlePass_Select, response.Encode())
}

type RoleGetLegendRewardRouter struct{ net.BaseRouter }

func (p *RoleGetLegendRewardRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	var message protocols.C_Role_GetLegendReward
	response := protocols.S_Role_GetLegendReward{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_GetLegendReward, response.Encode())
		return
	}
	score := db.DbManager.FindRoleAttrValueItemByAttrID(player.PID, constants.ROLE_ATTR_SCORE).Value
	allChanged := []protocols.T_Role_Item{}
	for _, cupNum := range message.ScoreVec {
		legendReward, exists := staticdata.LegendRewardBySeasonAndCup(currentLegendSeasonID, cupNum)
		if !exists || cupNum > score {
			response.Errorcode = taskInvalid
			request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_GetLegendReward, response.Encode())
			return
		}
		claimed, err := db.DbManager.FindRoleLegendReward(player.PID, currentLegendSeasonID, cupNum)
		if err == nil && claimed.IsPrize {
			response.Errorcode = taskAlreadyClaimed
			request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_GetLegendReward, response.Encode())
			return
		}
		changed, prizes, err := grantItemInfos(player.PID, legendReward.BoxItems)
		if err != nil {
			logrus.Error("grant legend reward: ", err)
			response.Errorcode = taskInvalid
			request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_GetLegendReward, response.Encode())
			return
		}
		if _, err := db.DbManager.UpsertRoleLegendReward(models.RoleLegendReward{
			RoleID:   player.PID,
			SeasonID: currentLegendSeasonID,
			CupNum:   cupNum,
			IsPrize:  true,
		}); err != nil {
			logrus.Error("mark legend reward claimed: ", err)
			response.Errorcode = taskInvalid
			request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_GetLegendReward, response.Encode())
			return
		}
		allChanged = append(allChanged, changed...)
		response.ScoreVec = append(response.ScoreVec, cupNum)
		response.Prize = append(response.Prize, prizes...)
	}
	if len(allChanged) > 0 {
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynItemData,
			(&protocols.S_Role_SynItemData{ChangeItem: allChanged}).Encode())
	}
	syncSeasonData(request, player.PID)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_GetLegendReward, response.Encode())
}

type RoleBattlePassGetRewardRouter struct{ net.BaseRouter }

func (p *RoleBattlePassGetRewardRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	var message protocols.C_Role_BattlePass_GetReward
	response := protocols.S_Role_BattlePass_GetReward{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = taskInvalid
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_BattlePass_GetReward, response.Encode())
		return
	}
	passCurrency := db.DbManager.FindRoleBagItemByItemID(player.PID, battlePassCurrencyItemID).ItemNum
	allChanged := []protocols.T_Role_Item{}
	for _, requested := range message.GetRewards {
		passReward, exists := staticdata.BattlePassRewardBySeasonAndCoin(currentLegendSeasonID, requested.Index)
		if !exists || passCurrency < requested.Index {
			response.Errorcode = taskInvalid
			request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_BattlePass_GetReward, response.Encode())
			return
		}
		extra := requested.Type == 2
		if extra && db.DbManager.FindRoleAttrValueItemByAttrID(player.PID, constants.ROLE_ATTR_BATTLE_PASS).Value <= 0 {
			response.Errorcode = taskInvalid
			request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_BattlePass_GetReward, response.Encode())
			return
		}
		if seasonPrizeClaimed(player.PID, requested.Index, extra) {
			response.Errorcode = 3
			request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_BattlePass_GetReward, response.Encode())
			return
		}

		infos := passReward.Prize
		if extra {
			infos = battlePassItemsWithSelection(player, passReward.ExtraPrize)
		}
		changed, prizes, err := grantItemInfos(player.PID, infos)
		if err != nil {
			logrus.Error("grant battle pass reward: ", err)
			response.Errorcode = taskInvalid
			request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_BattlePass_GetReward, response.Encode())
			return
		}
		if err := markSeasonPrizeClaimed(player.PID, requested.Index, extra); err != nil {
			logrus.Error("mark battle pass reward claimed: ", err)
			response.Errorcode = taskInvalid
			request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_BattlePass_GetReward, response.Encode())
			return
		}
		allChanged = append(allChanged, changed...)
		response.Prize = append(response.Prize, prizes...)
	}
	if len(allChanged) > 0 {
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynItemData,
			(&protocols.S_Role_SynItemData{ChangeItem: allChanged}).Encode())
	}
	syncSeasonData(request, player.PID)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_BattlePass_GetReward, response.Encode())
}
