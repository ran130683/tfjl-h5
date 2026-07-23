package apis

import (
	"bytes"
	"math/rand"
	"sort"
	"strconv"
	"sync"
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
)

var luckyGiftSelectionStore = struct {
	sync.Mutex
	Selections map[int64]map[int32]int32
}{
	Selections: map[int64]map[int32]int32{},
}

type randRechargeState struct {
	Index             int32
	DayHandRefreshNum int32
}

var randRechargeStore = struct {
	sync.Mutex
	State map[int64]map[int32]randRechargeState
}{
	State: map[int64]map[int32]randRechargeState{},
}

func rechargeDataForSync(roleID int64) protocols.T_Role_Recharge_Data {
	data := protocols.T_Role_Recharge_Data{Recharges: map[int32]protocols.T_Role_Recharge_Single{}}
	var recharges []models.RoleRecharge
	if err := db.DbManager.FindRoleRechargesByRoleID(roleID, &recharges); err != nil {
		logrus.Error("FindRoleRechargesByRoleID err:", err)
		return data
	}
	for _, recharge := range recharges {
		data.Recharges[recharge.RechargeID] = protocols.T_Role_Recharge_Single{
			BFirstPrize: recharge.BFirstPrize,
			TotalNum:    recharge.TotalNum,
			DayNum:      recharge.DayNum,
		}
	}
	return data
}

func currentGameTime() protocols.T_Game_Time {
	now := time.Now()
	return protocols.T_Game_Time{
		Year:    int32(now.Year()),
		Month:   int32(now.Month()),
		Day:     int32(now.Day()),
		Hour:    int32(now.Hour()),
		Minnute: int32(now.Minute()),
		Second:  int32(now.Second()),
		WeedDay: int32(now.Weekday()),
	}
}

func syncRoleRechargeData(request iface.IRequest, roleID int64) {
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynRoleRechargeData,
		(&protocols.S_Role_SynRoleRechargeData{Data: rechargeDataForSync(roleID)}).Encode())
}

func syncRoleItems(request iface.IRequest, changed []protocols.T_Role_Item) {
	if len(changed) == 0 {
		return
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynItemData,
		(&protocols.S_Role_SynItemData{ChangeItem: changed}).Encode())
}

func grantDropItems(roleID int64, items []staticdata.DropItem) ([]protocols.T_Role_Item, []protocols.T_Reward, error) {
	rewards, err := staticdata.ResolveDropItems(items)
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

func rememberLuckyGiftSelection(roleID int64, rechargeID, selectID int32) {
	luckyGiftSelectionStore.Lock()
	defer luckyGiftSelectionStore.Unlock()
	if luckyGiftSelectionStore.Selections[roleID] == nil {
		luckyGiftSelectionStore.Selections[roleID] = map[int32]int32{}
	}
	luckyGiftSelectionStore.Selections[roleID][rechargeID] = selectID
}

func takeLuckyGiftSelection(roleID int64, rechargeID int32) int32 {
	luckyGiftSelectionStore.Lock()
	defer luckyGiftSelectionStore.Unlock()
	selected := luckyGiftSelectionStore.Selections[roleID][rechargeID]
	delete(luckyGiftSelectionStore.Selections[roleID], rechargeID)
	return selected
}

func luckyGiftPrizeForSelection(roleID int64, rechargeID int32) ([]staticdata.DropItem, bool) {
	gift, ok := staticdata.LuckyGiftSelectByID(rechargeID)
	if !ok {
		return nil, false
	}
	selectedID := takeLuckyGiftSelection(roleID, rechargeID)
	if selectedID == 0 && len(gift.Prize) > 0 {
		selectedID = gift.Prize[0].ItemID
	}
	for _, option := range gift.Prize {
		if option.ItemID == selectedID {
			return []staticdata.DropItem{{
				DropType: 1,
				DropID:   option.ItemID,
				DropNum:  option.ItemNum,
			}}, true
		}
	}
	return nil, false
}

func selectedLuckyGiftCatalog() []staticdata.LuckyGiftSelect {
	// The shipped shop prefab has exactly five LuckyCard nodes. Pick one
	// representative package from each price tier so the later 328/648 packs
	// are visible instead of being hidden behind the first five config rows.
	wanted := []int32{6001, 6002, 6004, 6006, 6008}
	result := make([]staticdata.LuckyGiftSelect, 0, len(wanted))
	for _, id := range wanted {
		if gift, ok := staticdata.LuckyGiftSelectByID(id); ok {
			result = append(result, gift)
		}
	}
	if len(result) > 0 {
		return result
	}
	gifts := staticdata.AllLuckyGiftSelects()
	sort.Slice(gifts, func(i, j int) bool { return gifts[i].ID < gifts[j].ID })
	if len(gifts) > 5 {
		return gifts[:5]
	}
	return gifts
}

func randRechargeCandidates(groupID int32) []int32 {
	switch groupID {
	case 1:
		return []int32{5001, 5002, 5003, 5004, 5005, 5006, 5007, 5008, 5009, 5010, 5011, 5012, 5013, 5014, 5015, 5016, 5017, 5018, 5019, 5020, 5021, 5022, 5023}
	case 2, 3, 4, 5:
		start := int32(5101 + (groupID - 2))
		result := make([]int32, 0, 21)
		for id := start; id <= 5184; id += 4 {
			if _, ok := staticdata.RechargeByID(id); ok {
				result = append(result, id)
			}
		}
		return result
	case 6:
		return []int32{31, 33, 36, 39, 43, 47, 51, 55}
	case 7:
		return []int32{32, 34, 37, 40, 44, 48, 52, 56}
	default:
		return nil
	}
}

func randRechargeCurrent(roleID int64, groupID int32) (int32, randRechargeState) {
	candidates := randRechargeCandidates(groupID)
	if len(candidates) == 0 {
		return 0, randRechargeState{}
	}
	randRechargeStore.Lock()
	defer randRechargeStore.Unlock()
	if randRechargeStore.State[roleID] == nil {
		randRechargeStore.State[roleID] = map[int32]randRechargeState{}
	}
	state := randRechargeStore.State[roleID][groupID]
	if state.Index < 0 || int(state.Index) >= len(candidates) {
		state.Index = 0
	}
	randRechargeStore.State[roleID][groupID] = state
	return candidates[state.Index], state
}

func randRechargeAdvance(roleID int64, groupID int32) {
	candidates := randRechargeCandidates(groupID)
	if len(candidates) == 0 {
		return
	}
	randRechargeStore.Lock()
	defer randRechargeStore.Unlock()
	if randRechargeStore.State[roleID] == nil {
		randRechargeStore.State[roleID] = map[int32]randRechargeState{}
	}
	state := randRechargeStore.State[roleID][groupID]
	state.Index = (state.Index + 1) % int32(len(candidates))
	state.DayHandRefreshNum++
	randRechargeStore.State[roleID][groupID] = state
}

func randRechargeGroupData(roleID int64, groupID int32) protocols.T_RandRechargeGroup {
	rechargeID, state := randRechargeCurrent(roleID, groupID)
	group := protocols.T_RandRechargeGroup{
		GroupID:           groupID,
		NextRefreshCDTime: 24 * 60 * 60,
		Units:             map[int32]protocols.T_RandRechargeUnit{},
		DayHandRefreshNum: state.DayHandRefreshNum,
		NextHandRefreshCD: 0,
	}
	if rechargeID != 0 {
		recharge, _ := db.DbManager.FindRoleRecharge(roleID, rechargeID)
		group.Units[rechargeID] = protocols.T_RandRechargeUnit{BuyNum: recharge.TotalNum}
	}
	return group
}

func syncRandRechargeGroup(request iface.IRequest, roleID int64, groupID int32) {
	data := randRechargeGroupData(roleID, groupID)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynRandRechargeData,
		(&protocols.S_Role_SynRandRechargeData{GroupID: groupID, GroupData: data}).Encode())
}

func deductItemInfos(roleID int64, costs []staticdata.ItemInfo) ([]protocols.T_Role_Item, bool, error) {
	changed := make([]protocols.T_Role_Item, 0, len(costs))
	for _, cost := range costs {
		if cost.ItemNum <= 0 {
			continue
		}
		item := db.DbManager.FindRoleBagItemByItemID(roleID, cost.ItemID)
		if item == (protocols.T_Role_Item{}) || item.ItemNum < cost.ItemNum {
			return changed, false, nil
		}
		updated, err := db.DbManager.ChangeRoleBagItemNumByItemID(roleID, cost.ItemID, -cost.ItemNum)
		if err != nil {
			return changed, false, err
		}
		changed = append(changed, updated)
	}
	return changed, true, nil
}

func deductDropItems(roleID int64, costs []staticdata.DropItem) ([]protocols.T_Role_Item, bool, error) {
	itemCosts := make([]staticdata.ItemInfo, 0, len(costs))
	for _, cost := range costs {
		if cost.DropNum <= 0 {
			continue
		}
		itemCosts = append(itemCosts, staticdata.ItemInfo{ItemID: cost.DropID, ItemNum: cost.DropNum})
	}
	return deductItemInfos(roleID, itemCosts)
}

func dailyRandShopDate() string {
	return time.Now().Format("2006-01-02")
}

func selectRandShopItem(position staticdata.RandShopPosition, score, previousItemID int32) int32 {
	items := staticdata.RandShopItemsByGroup(position.Group, score)
	if len(items) == 0 {
		return 0
	}
	if len(items) > 1 && previousItemID != 0 {
		filtered := items[:0]
		for _, item := range items {
			if item.ID != previousItemID {
				filtered = append(filtered, item)
			}
		}
		if len(filtered) > 0 {
			items = filtered
		}
	}
	totalWeight := int32(0)
	for _, item := range items {
		if item.Weight > 0 {
			totalWeight += item.Weight
		}
	}
	if totalWeight <= 0 {
		sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
		return items[0].ID
	}
	roll := int32(rand.Intn(int(totalWeight)))
	for _, item := range items {
		if item.Weight <= 0 {
			continue
		}
		roll -= item.Weight
		if roll < 0 {
			return item.ID
		}
	}
	return items[len(items)-1].ID
}

func buildRandShopState(player *core.Player, shopID int32, oldPositions map[string]models.RoleRandShopPosition) models.RoleRandShop {
	state := models.RoleRandShop{
		RoleID:        player.PID,
		ShopID:        shopID,
		DailyDate:     dailyRandShopDate(),
		Positions:     map[string]models.RoleRandShopPosition{},
		DayRefreshNum: 0,
		DayCDTime:     0,
	}
	shop, ok := staticdata.RandShopByID(shopID)
	if !ok {
		return state
	}
	score := db.DbManager.FindRoleAttrValueItemByAttrID(player.PID, constants.ROLE_ATTR_SCORE).Value
	for _, positionID := range shop.Positions {
		position, ok := staticdata.RandShopPositionByID(positionID)
		if !ok {
			continue
		}
		key := strconv.FormatInt(int64(positionID), 10)
		if position.ConditionScore > 0 && score < position.ConditionScore {
			state.Positions[key] = models.RoleRandShopPosition{}
			continue
		}
		var previousItemID int32
		if oldPositions != nil {
			previousItemID = oldPositions[key].ShopItemID
		}
		state.Positions[key] = models.RoleRandShopPosition{
			ShopItemID:     selectRandShopItem(position, score, previousItemID),
			BuyNum:         0,
			ReplaceNeedNum: position.ReplaceNeedNum,
		}
	}
	return state
}

func randShopDataFromState(state models.RoleRandShop) protocols.T_RandShopIDData {
	data := protocols.T_RandShopIDData{
		Positions:     map[int32]protocols.T_RandShopPositionData{},
		DayRefreshNum: state.DayRefreshNum,
		DayCDTime:     state.DayCDTime,
	}
	for key, position := range state.Positions {
		positionID, err := strconv.ParseInt(key, 10, 32)
		if err != nil {
			continue
		}
		data.Positions[int32(positionID)] = protocols.T_RandShopPositionData{
			ShopItemID:     position.ShopItemID,
			BuyNum:         position.BuyNum,
			ReplaceNeedNum: position.ReplaceNeedNum,
		}
	}
	return data
}

func getRandShopState(player *core.Player, shopID int32) models.RoleRandShop {
	state, err := db.DbManager.FindRoleRandShop(player.PID, shopID)
	if err != nil || state.DailyDate != dailyRandShopDate() || len(state.Positions) == 0 {
		state = buildRandShopState(player, shopID, nil)
		if _, upsertErr := db.DbManager.UpsertRoleRandShop(state); upsertErr != nil {
			logrus.Error("UpsertRoleRandShop init err:", upsertErr)
		}
	}
	return state
}

func syncRandShop(request iface.IRequest, player *core.Player, shopID int32) {
	state := getRandShopState(player, shopID)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynRandShopData,
		(&protocols.S_Role_SynRandShopData{ShopID: shopID, ShopData: randShopDataFromState(state)}).Encode())
}

type RoleGetRandShopRouter struct{ net.BaseRouter }

func (p *RoleGetRandShopRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	message := protocols.C_Role_GetRandShop{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		logrus.Error("GetRandShop decode err:", err)
		return
	}
	syncRandShop(request, player, message.ShopID)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_GetRandShop,
		(&protocols.S_Role_GetRandShop{ShopID: message.ShopID}).Encode())
}

type RoleRandShopRefreshRouter struct{ net.BaseRouter }

func (p *RoleRandShopRefreshRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	message := protocols.C_Role_RandShopRefresh{}
	response := protocols.S_Role_RandShopRefresh{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopRefresh, response.Encode())
		return
	}
	current := getRandShopState(player, message.ShopID)
	shop, exists := staticdata.RandShopByID(message.ShopID)
	if !exists {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopRefresh, response.Encode())
		return
	}
	maxRefreshNum := int32(len(shop.DayCDRefreshNum))
	if maxRefreshNum <= 0 {
		maxRefreshNum = 3
	}
	if current.DayRefreshNum >= maxRefreshNum {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopRefresh, response.Encode())
		return
	}
	refreshed := buildRandShopState(player, message.ShopID, current.Positions)
	refreshed.DayRefreshNum = current.DayRefreshNum + 1
	if _, err := db.DbManager.UpsertRoleRandShop(refreshed); err != nil {
		logrus.Error("UpsertRoleRandShop refresh err:", err)
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopRefresh, response.Encode())
		return
	}
	syncRandShop(request, player, message.ShopID)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopRefresh, response.Encode())
}

type RoleRandShopBuyRouter struct{ net.BaseRouter }

func (p *RoleRandShopBuyRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	message := protocols.C_Role_RandShopBuy{}
	response := protocols.S_Role_RandShopBuy{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopBuy, response.Encode())
		return
	}
	state := getRandShopState(player, message.ShopID)
	positionKey := strconv.FormatInt(int64(message.ShopPosition), 10)
	positionData, exists := state.Positions[positionKey]
	if !exists || positionData.ShopItemID != message.ShopItemID || positionData.ShopItemID == 0 {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopBuy, response.Encode())
		return
	}
	item, exists := staticdata.RandShopItemByID(message.ShopItemID)
	if !exists {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopBuy, response.Encode())
		return
	}
	if item.BuyNum > 0 && positionData.BuyNum >= item.BuyNum {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopBuy, response.Encode())
		return
	}
	changed, enough, err := deductDropItems(player.PID, item.Cost)
	if err != nil || !enough {
		if err != nil {
			logrus.Error("deduct rand shop cost: ", err)
		}
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopBuy, response.Encode())
		return
	}
	awarded, prizes, err := grantDropItems(player.PID, item.Give)
	if err != nil {
		logrus.Error("grant rand shop item: ", err)
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopBuy, response.Encode())
		return
	}
	changed = append(changed, awarded...)
	response.Prize = prizes
	positionData.BuyNum++
	state.Positions[positionKey] = positionData
	if _, err := db.DbManager.UpsertRoleRandShop(state); err != nil {
		logrus.Error("UpsertRoleRandShop buy err:", err)
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopBuy, response.Encode())
		return
	}
	syncRoleItems(request, changed)
	syncRandShop(request, player, message.ShopID)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandShopBuy, response.Encode())
}

type RoleGetServerTimeRouter struct{ net.BaseRouter }

func (p *RoleGetServerTimeRouter) Handle(request iface.IRequest) {
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_Get_Server_Time,
		(&protocols.S_Role_Get_Server_Time{TGameTime: currentGameTime()}).Encode())
}

type RoleSynLuckyGiftRouter struct{ net.BaseRouter }

func (p *RoleSynLuckyGiftRouter) Handle(request iface.IRequest) {
	gifts := selectedLuckyGiftCatalog()
	response := protocols.S_Role_SynLuckyGift{}
	for i, gift := range gifts {
		if i >= 5 {
			break
		}
		response.LuckyGifts = append(response.LuckyGifts, protocols.T_LuckyGiftData{
			TimeID:     int32(i + 1),
			RechargeID: gift.ID,
			LastTime:   24 * 60 * 60,
			SelectID:   0,
			IsBuy:      false,
		})
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SynLuckyGift, response.Encode())
}

type RoleSelectLuckyGiftRouter struct{ net.BaseRouter }

func (p *RoleSelectLuckyGiftRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	message := protocols.C_Role_SelectLuckyGift{}
	response := protocols.S_Role_SelectLuckyGift{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SelectLuckyGift, response.Encode())
		return
	}
	gifts := selectedLuckyGiftCatalog()
	index := int(message.TimeID - 1)
	if index < 0 || index >= len(gifts) || index >= 5 {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SelectLuckyGift, response.Encode())
		return
	}
	response.LuckyGift = protocols.T_LuckyGiftData{
		TimeID:     message.TimeID,
		RechargeID: gifts[index].ID,
		LastTime:   24 * 60 * 60,
		SelectID:   message.SelectID,
		IsBuy:      false,
	}
	rememberLuckyGiftSelection(player.PID, response.LuckyGift.RechargeID, message.SelectID)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_SelectLuckyGift, response.Encode())
}

type RoleGetRandRechargeRouter struct{ net.BaseRouter }

func (p *RoleGetRandRechargeRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	message := protocols.C_Role_GetRandRecharge{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_GetRandRecharge,
			(&protocols.S_Role_GetRandRecharge{GroupID: 0}).Encode())
		return
	}
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_GetRandRecharge,
		(&protocols.S_Role_GetRandRecharge{GroupID: message.GroupID}).Encode())
	syncRandRechargeGroup(request, player.PID, message.GroupID)
}

type RoleRandRechargeRefreshRouter struct{ net.BaseRouter }

func (p *RoleRandRechargeRefreshRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	message := protocols.C_Role_RandRechargeRefresh{}
	response := protocols.S_Role_RandRechargeRefresh{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandRechargeRefresh, response.Encode())
		return
	}
	response.GroupID = message.GroupID
	randRechargeAdvance(player.PID, message.GroupID)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Role_RandRechargeRefresh, response.Encode())
	syncRandRechargeGroup(request, player.PID, message.GroupID)
}

type RechargeRoleRechargeRouter struct{ net.BaseRouter }

func (p *RechargeRoleRechargeRouter) Handle(request iface.IRequest) {
	player, ok := playerForTask(request)
	if !ok {
		return
	}
	message := protocols.C_Recharge_Role_Recharge{}
	response := protocols.S_Recharge_Role_Recharge{}
	if err := message.Decode(bytes.NewBuffer(request.GetData()), player.Key); err != nil {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Recharge_Role_Recharge, response.Encode())
		return
	}
	response.RechargeID = message.RechargeID
	response.RechargeNum = message.RechargeNum
	response.WxPayType = message.WxPayType
	if response.RechargeNum <= 0 {
		response.RechargeNum = 1
	}
	config, exists := staticdata.RechargeByID(message.RechargeID)
	if !exists {
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Recharge_Role_Recharge, response.Encode())
		return
	}
	current, _ := db.DbManager.FindRoleRecharge(player.PID, message.RechargeID)
	firstPrize := !current.BFirstPrize && len(config.FirstPrize) > 0
	prizeItems := config.Prize
	if firstPrize {
		prizeItems = config.FirstPrize
	}
	if selectedPrize, ok := luckyGiftPrizeForSelection(player.PID, message.RechargeID); ok {
		prizeItems = selectedPrize
	}
	var allChanged []protocols.T_Role_Item
	var allPrizes []protocols.T_Reward
	for i := int32(0); i < response.RechargeNum; i++ {
		changed, prizes, err := grantDropItems(player.PID, prizeItems)
		if err != nil {
			logrus.Error("grant recharge prize: ", err)
			response.Errorcode = 1
			request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Recharge_Role_Recharge, response.Encode())
			return
		}
		allChanged = append(allChanged, changed...)
		allPrizes = append(allPrizes, prizes...)
	}
	if _, err := db.DbManager.IncrementRoleRecharge(player.PID, message.RechargeID, response.RechargeNum, firstPrize); err != nil {
		logrus.Error("update role recharge: ", err)
		response.Errorcode = 1
		request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Recharge_Role_Recharge, response.Encode())
		return
	}
	response.Prize = allPrizes
	syncRoleItems(request, allChanged)
	syncRoleRechargeData(request, player.PID)
	request.GetConnection().SendMessage(request.GetMsgType(), protocols.P_Recharge_Role_Recharge, response.Encode())
}
