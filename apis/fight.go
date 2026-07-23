package apis

import (
	"bytes"
	"tfjl-h5/constants"
	"tfjl-h5/core"
	"tfjl-h5/db"
	"tfjl-h5/iface"
	"tfjl-h5/net"
	"tfjl-h5/protocols"

	"github.com/sirupsen/logrus"
)

func fightBalanceRoleFromDetail(detail protocols.T_Fight_Role_Detail_Info) protocols.T_FightBalance_Role {
	heros := make(map[int64]protocols.T_FightBalance_Hero, len(detail.Heros))
	var heroDamageTotal int64
	for uuid, hero := range detail.Heros {
		heros[uuid] = protocols.T_FightBalance_Hero{
			HeroID:      hero.HeroID,
			DamageTotal: hero.DamageTotal,
		}
		heroDamageTotal += hero.DamageTotal
	}

	typeMonsters := make(map[int32]protocols.T_FightBalance_TypMonster, len(detail.TypeMonster))
	for monsterType, monster := range detail.TypeMonster {
		typeMonsters[monsterType] = protocols.T_FightBalance_TypMonster{
			DeathNum: monster.DeathNum,
		}
	}

	totalHarm := detail.StatisticInfo.TotalDamage
	if totalHarm == 0 {
		totalHarm = heroDamageTotal
	}
	return protocols.T_FightBalance_Role{
		RoleAbstract:  detail.RoleAbstract,
		Heros:         heros,
		TypeMonster:   typeMonsters,
		TotalHarm:     totalHarm,
		StatisticInfo: detail.StatisticInfo,
	}
}

func fightBalanceRolesFromReport(roleInfo map[int64]protocols.T_Fight_Role_Detail_Info) map[int64]protocols.T_FightBalance_Role {
	roles := make(map[int64]protocols.T_FightBalance_Role, len(roleInfo))
	for roleID, detail := range roleInfo {
		roles[roleID] = fightBalanceRoleFromDetail(detail)
	}
	return roles
}

func fightSettlementPrize(freshStart bool) []protocols.T_Reward {
	if freshStart {
		return []protocols.T_Reward{
			{DropType: 1, DropID: 1001, DropNum: 100},
			{DropType: 1, DropID: 1002, DropNum: 5},
			{DropType: 2, DropID: 28, DropNum: 1},
		}
	}
	return []protocols.T_Reward{
		{DropType: 1, DropID: 1001, DropNum: 9999},
		{DropType: 1, DropID: 1002, DropNum: 999},
		{DropType: 2, DropID: 28, DropNum: 999},
		{DropType: 2, DropID: 9, DropNum: 999},
		{DropType: 2, DropID: 24, DropNum: 999},
		{DropType: 1, DropID: 1006, DropNum: 999},
		{DropType: 1, DropID: 1008, DropNum: 999},
		{DropType: 2, DropID: 18, DropNum: 999},
	}
}

func awardFightRewards(roleID int64, prizes []protocols.T_Reward) []protocols.T_Role_Item {
	changedItems := []protocols.T_Role_Item{}
	for _, prize := range prizes {
		var (
			items []protocols.T_Role_Item
			err   error
		)
		if prize.DropType == 1 {
			item, changeErr := db.DbManager.ChangeRoleBagItemNumByItemID(roleID, prize.DropID, prize.DropNum)
			if changeErr == nil {
				items = []protocols.T_Role_Item{item}
			}
			err = changeErr
		} else if prize.DropType == 2 {
			items, err = db.DbManager.AwardHeroFragments(roleID, prize.DropID, prize.DropNum)
		}
		if err != nil {
			logrus.Error("persist fight reward: ", err)
			continue
		}
		changedItems = append(changedItems, items...)
	}
	return changedItems
}

// 对战-提交结束结果到主逻辑服务器（单人）
type FightReportResultToLogicRouter struct {
	net.BaseRouter
}

func (p *FightReportResultToLogicRouter) Handle(request iface.IRequest) {
	logrus.Info("*************************** 对战-提交结束结果到主逻辑服务器（单人） ***************************")
	roleID, err := request.GetConnection().GetProperty("roleID")
	if err != nil {
		logrus.Error("GetProperty error:", err)
		return
	}
	player := core.WorldMgrObj.GetPlayerByPID(roleID.(int64))

	var cFightReportResultToLogic = protocols.C_Fight_Report_Result_To_Logic{}
	cFightReportResultToLogic.Decode(bytes.NewBuffer(request.GetData()), player.Key)
	logrus.Infof("cFightReportResultToLogic: %#v", cFightReportResultToLogic)
	prizes := fightSettlementPrize(player.FreshStart)

	var sRoleFightBalance = protocols.S_Role_FightBalance{
		Type:   cFightReportResultToLogic.ReportData.FightType,
		BWin:   cFightReportResultToLogic.ReportData.IsWin,
		Roles:  fightBalanceRolesFromReport(cFightReportResultToLogic.ReportData.FightRoleInfo),
		Round:  cFightReportResultToLogic.ReportData.FightRoleInfo[player.PID].Round,
		Battle: map[int32]protocols.T_FightBalance_Battle{},
		Coopration: map[int32]protocols.T_FightBalance_CoopRation{
			0: {
				Prize:      prizes,
				Extraprize: []protocols.T_Reward{},
			},
		},
		RandomArena:        map[int64]protocols.T_FightBalance_RandomArena{},
		GoldenLeague:       map[int32]protocols.T_FightBlance_GoldenLeague{},
		ActivityCoopration: map[int32]protocols.T_FightBalance_Activity_CoopRation{},
		ExtraData:          map[int32]protocols.T_FightBalance_ExtraData{},
	}
	if cFightReportResultToLogic.ReportData.FightType == constants.FIGHT_TYPE_BATTLE {
		sRoleFightBalance.Battle[0] = protocols.T_FightBalance_Battle{
			Winner: protocols.T_FightBalance_Battle_Winner{
				Prize:          []protocols.T_Reward{{DropType: 1, DropID: constants.ROLE_ATTR_SCORE, DropNum: 10}},
				EncouragePrize: []protocols.T_Reward{},
				SeriesWinPrize: []protocols.T_Reward{},
			},
			Loster: protocols.T_FightBalance_Battle_Loster{
				LostDec:   []protocols.T_Reward{{DropType: 1, DropID: constants.ROLE_ATTR_SCORE, DropNum: 5}},
				LostPrize: []protocols.T_Reward{},
			},
		}
	}
	if player.FreshStart {
		changedItems := awardFightRewards(player.PID, prizes)
		syncRoleItems(request, changedItems)
	}
	if changedTasks := updateFightTasks(player.PID, cFightReportResultToLogic.ReportData); len(changedTasks) > 0 {
		sendTaskSync(request, changedTasks...)
	}
	if cFightReportResultToLogic.ReportData.FightType == constants.FIGHT_TYPE_BATTLE {
		// 对战结算数据
	} else if cFightReportResultToLogic.ReportData.FightType == constants.FIGHT_TYPE_COOPERATION {
		// 合作
	} else if cFightReportResultToLogic.ReportData.FightType == constants.FIGHT_TYPE_BATTLE_GREAT_SAILING {
		// 大航海
		var sFightReportPhaseResultToLogic = protocols.S_Fight_Report_Result_To_Logic{Errorcode: 0}
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Fight_Report_Phase_Result_To_Logic, sFightReportPhaseResultToLogic.Encode())
	} else if cFightReportResultToLogic.ReportData.FightType == constants.FIGHT_TYPE_WEEK_COOPERATION {
		// 寒冰堡
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_FightBalance, sRoleFightBalance.Encode())
}

type RoleFightBalanceReceiveAdditionalRouter struct{ net.BaseRouter }

func (p *RoleFightBalanceReceiveAdditionalRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	response := protocols.S_Role_FightBalanceReceiveAdditional{
		Errorcode: 0,
		FightType: constants.FIGHT_TYPE_BATTLE,
		Prize: []protocols.T_Reward{
			{DropType: 1, DropID: 1001, DropNum: 100},
			{DropType: 1, DropID: 1002, DropNum: 10},
		},
	}
	changedItems := awardFightRewards(player.PID, response.Prize)
	syncRoleItems(request, changedItems)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_FightBalanceReceiveAdditional, response.Encode())
}

type RoleReceiveFightWinExtraRouter struct{ net.BaseRouter }

func (p *RoleReceiveFightWinExtraRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	message := protocols.C_Role_ReceiveFightWinExtra{}
	response := protocols.S_Role_ReceiveFightWinExtra{Errorcode: 0}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_ReceiveFightWinExtra, response.Encode())
		return
	}
	if message.IsReceive {
		response.Prize = []protocols.T_Reward{
			{DropType: 1, DropID: 1001, DropNum: 100},
			{DropType: 1, DropID: 1002, DropNum: 10},
		}
		changedItems := awardFightRewards(player.PID, response.Prize)
		syncRoleItems(request, changedItems)
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_ReceiveFightWinExtra, response.Encode())
}

// 对战-每阶段结果提交到主逻辑服务器（单人）
type FightReportPhaseResultToLogicRouter struct {
	net.BaseRouter
}

func (p *FightReportPhaseResultToLogicRouter) Handle(request iface.IRequest) {
	logrus.Info("*************************** 对战-每阶段结果提交到主逻辑服务器（单人） ***************************")
	roleID, err := request.GetConnection().GetProperty("roleID")
	if err != nil {
		logrus.Error("GetProperty error:", err)
		return
	}
	player := core.WorldMgrObj.GetPlayerByPID(roleID.(int64))

	var cFightReportResultToLogic = protocols.C_Fight_Report_Result_To_Logic{}
	cFightReportResultToLogic.Decode(bytes.NewBuffer(request.GetData()), player.Key)
	logrus.Infof("cFightReportResultToLogic: %#v", cFightReportResultToLogic)

	if cFightReportResultToLogic.ReportData.FightType == constants.FIGHT_TYPE_BATTLE {
		// 对战
		var sFightReportPhaseResultToLogic = protocols.S_Fight_Report_Result_To_Logic{Errorcode: 0}
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Fight_Report_Phase_Result_To_Logic, sFightReportPhaseResultToLogic.Encode())
	} else if cFightReportResultToLogic.ReportData.FightType == constants.FIGHT_TYPE_COOPERATION {
		// 合作
		var sFightReportPhaseResultToLogic = protocols.S_Fight_Report_Result_To_Logic{Errorcode: 0}
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Fight_Report_Phase_Result_To_Logic, sFightReportPhaseResultToLogic.Encode())
	} else if cFightReportResultToLogic.ReportData.FightType == constants.FIGHT_TYPE_BATTLE_GREAT_SAILING {
		// 大航海
		var sFightReportPhaseResultToLogic = protocols.S_Fight_Report_Result_To_Logic{Errorcode: 0}
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Fight_Report_Phase_Result_To_Logic, sFightReportPhaseResultToLogic.Encode())
	}
}
