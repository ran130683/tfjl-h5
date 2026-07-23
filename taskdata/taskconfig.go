package taskdata

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand"
	"strconv"
	"strings"
)

type Task struct {
	ID           int32
	Type         int32
	ShowType     int32
	ClientType   int32
	GroupType    int32
	Init         bool
	FinishCount  int32
	FinishParams [5]int32
	PrizeID      int32
	ExtraPrizeID int32
	NextTask     []int32
}

type DropEntry struct {
	ItemID int32
	Min    int32
	Max    int32
	Weight int32
}

type Drop struct {
	ID        int32
	Type      int32
	Count     int32
	Exclusive bool
	Entries   []DropEntry
}

type TaskBox struct {
	GroupType      int32
	BoxID          int32
	NeedBoxItemNum int32
	PrizeID        int32
}

type Reward struct {
	ItemType int32
	ItemID   int32
	ItemNum  int32
}

type ItemInfo struct {
	ItemID  int32
	ItemNum int32
}

type DropItem struct {
	DropType int32
	DropID   int32
	DropNum  int32
}

type ItemDetail struct {
	ID      int32
	Type    int32
	Quality int32
}

type BattlePassReward struct {
	ID         int32
	SeasonID   int32
	CoinNum    int32
	Prize      []ItemInfo
	ExtraPrize []ItemInfo
	HeroID     int32
}

type LegendReward struct {
	ID       int32
	SeasonID int32
	CupNum   int32
	BoxItems []ItemInfo
}

type RandShop struct {
	ID              int32
	Positions       []int32
	DayCDRefreshNum []int32
}

type RandShopPosition struct {
	ID             int32
	Group          int32
	ReplaceGroup   int32
	ReplaceNeedNum int32
	ConditionScore int32
	ConditionLevel int32
	ConditionRound int32
}

type RandShopItem struct {
	ID       int32
	Group    int32
	Cost     []DropItem
	Give     []DropItem
	BuyNum   int32
	Weight   int32
	MinScore int32
	MaxScore int32
}

type Recharge struct {
	ID             int32
	Money          int32
	FirstPrize     []DropItem
	Prize          []DropItem
	LimitMaxNum    int32
	LimitMaxDayNum int32
	ExtraType      int32
	ExtraParam1    int32
	ExtraParam2    int32
}

type CostGet struct {
	ID        int32
	Cost      []ItemInfo
	Get       []ItemInfo
	DayMaxNum int32
}

type LuckyGiftSelect struct {
	ID    int32
	Prize []SeasonItem
	Limit int32
}

type SeasonItem struct {
	ItemID  int32
	ItemNum int32
	Season  int32
}

var (
	tasks             map[int32]Task
	drops             map[int32]Drop
	taskBoxes         map[string]TaskBox
	itemTypes         map[int32]int32
	itemDetails       map[int32]ItemDetail
	battlePassRewards map[string]BattlePassReward
	legendRewards     map[string]LegendReward
	randShops         map[int32]RandShop
	randShopPositions map[int32]RandShopPosition
	randShopItems     map[int32]RandShopItem
	recharges         map[int32]Recharge
	costGets          map[int32]CostGet
	luckyGiftSelects  map[int32]LuckyGiftSelect
)

// Load reads the exact configuration files embedded in the shipped H5 client.
func Load(fileSystem fs.FS) error {
	read := func(path string) ([]byte, error) {
		data, err := fs.ReadFile(fileSystem, path)
		if err != nil {
			return nil, fmt.Errorf("read task configuration %s: %w", path, err)
		}
		return data, nil
	}
	taskAsset, err := read("static/assets/resources/import/51/51a71716-886a-4882-9fc0-e8ad2c30e313.7ea28.json")
	if err != nil {
		return err
	}
	dropAsset, err := read("static/assets/resources/import/69/69ff171a-0f36-4596-8062-ff4979d4e7d7.73089.json")
	if err != nil {
		return err
	}
	boxAsset, err := read("static/assets/resources/import/61/613de438-2ed4-4037-8396-dde4a5cc7cb5.956e6.json")
	if err != nil {
		return err
	}
	itemAsset, err := read("static/assets/resources/import/24/24ea269c-ed5d-4779-8bd0-3f6e9602d548.fa37e.json")
	if err != nil {
		return err
	}
	battlePassAsset, err := read("static/assets/resources/import/cc/cc318068-8948-4d01-9542-b278f639c136.11aa5.json")
	if err != nil {
		return err
	}
	legendAsset, err := read("static/assets/resources/import/36/3646a110-3f24-4757-9995-d21920ae580d.9d28c.json")
	if err != nil {
		return err
	}
	randShopAsset, err := read("static/assets/resources/import/00/00901a97-609a-402d-a260-c5e6a14e16c5.82975.json")
	if err != nil {
		return err
	}
	randShopItemAsset, err := read("static/assets/resources/import/c3/c3b67a0a-f066-4f85-85be-a58d189808eb.6b931.json")
	if err != nil {
		return err
	}
	randShopPositionAsset, err := read("static/assets/resources/import/84/846253e0-f797-4c98-a467-2d52c427a7db.5f6e2.json")
	if err != nil {
		return err
	}
	rechargeAsset, err := read("static/assets/resources/import/b7/b70d906f-dcbf-4726-b419-c67cb77640ab.0f8af.json")
	if err != nil {
		return err
	}
	costGetAsset, err := read("static/assets/resources/import/46/46665bdf-cdfb-4af5-a48e-f6941d4fc99d.56f09.json")
	if err != nil {
		return err
	}
	luckyGiftSelectAsset, err := read("static/assets/resources/import/e8/e8f13f2a-5b08-46ad-b6cc-a9678f74a9a7.d5843.json")
	if err != nil {
		return err
	}
	if tasks, err = parseTasks(taskAsset); err != nil {
		return err
	}
	if drops, err = parseDrops(dropAsset); err != nil {
		return err
	}
	if taskBoxes, err = parseTaskBoxes(boxAsset); err != nil {
		return err
	}
	if itemDetails, err = parseItemDetails(itemAsset); err != nil {
		return err
	}
	itemTypes = make(map[int32]int32, len(itemDetails))
	for id, detail := range itemDetails {
		itemTypes[id] = detail.Type
	}
	if battlePassRewards, err = parseBattlePassRewards(battlePassAsset); err != nil {
		return err
	}
	if legendRewards, err = parseLegendRewards(legendAsset); err != nil {
		return err
	}
	if randShops, err = parseRandShops(randShopAsset); err != nil {
		return err
	}
	if randShopItems, err = parseRandShopItems(randShopItemAsset); err != nil {
		return err
	}
	if randShopPositions, err = parseRandShopPositions(randShopPositionAsset); err != nil {
		return err
	}
	if recharges, err = parseRecharges(rechargeAsset); err != nil {
		return err
	}
	if costGets, err = parseCostGets(costGetAsset); err != nil {
		return err
	}
	if luckyGiftSelects, err = parseLuckyGiftSelects(luckyGiftSelectAsset); err != nil {
		return err
	}
	return nil
}

func TaskByID(id int32) (Task, bool) {
	task, ok := tasks[id]
	return task, ok
}

func AllTasks() []Task {
	result := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		result = append(result, task)
	}
	return result
}

func BoxByID(groupType, boxID int32) (TaskBox, bool) {
	box, ok := taskBoxes[boxKey(groupType, boxID)]
	return box, ok
}

func ItemDetailByID(id int32) (ItemDetail, bool) {
	detail, ok := itemDetails[id]
	return detail, ok
}

func BattlePassRewardBySeasonAndCoin(seasonID, coinNum int32) (BattlePassReward, bool) {
	reward, ok := battlePassRewards[battlePassKey(seasonID, coinNum)]
	return reward, ok
}

func LegendRewardBySeasonAndCup(seasonID, cupNum int32) (LegendReward, bool) {
	reward, ok := legendRewards[battlePassKey(seasonID, cupNum)]
	return reward, ok
}

func RandShopByID(id int32) (RandShop, bool) {
	shop, ok := randShops[id]
	return shop, ok
}

func RandShopPositionByID(id int32) (RandShopPosition, bool) {
	position, ok := randShopPositions[id]
	return position, ok
}

func RandShopItemsByGroup(group, score int32) []RandShopItem {
	result := make([]RandShopItem, 0)
	for _, item := range randShopItems {
		if item.Group != group {
			continue
		}
		if item.MinScore > 0 && score < item.MinScore {
			continue
		}
		if item.MaxScore > 0 && score > item.MaxScore {
			continue
		}
		result = append(result, item)
	}
	return result
}

func RandShopItemByID(id int32) (RandShopItem, bool) {
	item, ok := randShopItems[id]
	return item, ok
}

func RechargeByID(id int32) (Recharge, bool) {
	recharge, ok := recharges[id]
	return recharge, ok
}

func CostGetByID(id int32) (CostGet, bool) {
	costGet, ok := costGets[id]
	return costGet, ok
}

func AllLuckyGiftSelects() []LuckyGiftSelect {
	result := make([]LuckyGiftSelect, 0, len(luckyGiftSelects))
	for _, gift := range luckyGiftSelects {
		result = append(result, gift)
	}
	return result
}

func LuckyGiftSelectByID(id int32) (LuckyGiftSelect, bool) {
	gift, ok := luckyGiftSelects[id]
	return gift, ok
}

func ResolveDrop(id int32) ([]Reward, error) {
	return resolveDrop(id, 0)
}

func ResolveItemInfos(items []ItemInfo) ([]Reward, error) {
	rewards := make([]Reward, 0, len(items))
	for _, item := range items {
		if item.ItemNum <= 0 {
			continue
		}
		if detail, ok := itemDetails[item.ItemID]; ok {
			rewards = append(rewards, Reward{
				ItemType: detail.Type,
				ItemID:   item.ItemID,
				ItemNum:  item.ItemNum,
			})
			continue
		}
		if _, ok := drops[item.ItemID]; ok {
			for i := int32(0); i < item.ItemNum; i++ {
				dropRewards, err := ResolveDrop(item.ItemID)
				if err != nil {
					return nil, err
				}
				rewards = append(rewards, dropRewards...)
			}
			continue
		}
		return nil, fmt.Errorf("unknown configured item/drop %d", item.ItemID)
	}
	return rewards, nil
}

func ResolveDropItems(items []DropItem) ([]Reward, error) {
	rewards := make([]Reward, 0, len(items))
	for _, item := range items {
		if item.DropNum <= 0 {
			continue
		}
		if detail, ok := itemDetails[item.DropID]; ok {
			rewards = append(rewards, Reward{ItemType: detail.Type, ItemID: item.DropID, ItemNum: item.DropNum})
			continue
		}
		if _, ok := drops[item.DropID]; ok {
			for i := int32(0); i < item.DropNum; i++ {
				dropRewards, err := ResolveDrop(item.DropID)
				if err != nil {
					return nil, err
				}
				rewards = append(rewards, dropRewards...)
			}
			continue
		}
		return nil, fmt.Errorf("unknown configured item/drop %d", item.DropID)
	}
	return rewards, nil
}

func resolveDrop(id int32, depth int) ([]Reward, error) {
	if depth > 10 {
		return nil, fmt.Errorf("drop %d nested too deeply", id)
	}
	drop, ok := drops[id]
	if !ok {
		return nil, fmt.Errorf("drop %d not found", id)
	}
	if len(drop.Entries) == 0 {
		return nil, nil
	}

	entries := drop.Entries
	if drop.Type == 1 {
		entries = randomEntries(drop)
	}
	rewards := make([]Reward, 0, len(entries))
	for _, entry := range entries {
		amount := entry.Min
		if entry.Max > entry.Min {
			amount += int32(rand.Intn(int(entry.Max-entry.Min) + 1))
		}
		if amount <= 0 {
			continue
		}
		itemType, isItem := itemTypes[entry.ItemID]
		_, isNestedDrop := drops[entry.ItemID]
		if isNestedDrop && (!isItem || isNestedCardDrop(entry.ItemID)) {
			for i := int32(0); i < amount; i++ {
				nestedRewards, err := resolveDrop(entry.ItemID, depth+1)
				if err != nil {
					return nil, err
				}
				rewards = append(rewards, nestedRewards...)
			}
			continue
		}
		if !isItem {
			return nil, fmt.Errorf("drop %d references unknown item/drop %d", id, entry.ItemID)
		}
		rewards = append(rewards, Reward{
			ItemType: itemType,
			ItemID:   entry.ItemID,
			ItemNum:  amount,
		})
	}
	return rewards, nil
}

func isNestedCardDrop(id int32) bool {
	return id >= 3000 && id < 5000
}

func randomEntries(drop Drop) []DropEntry {
	count := drop.Count
	if count <= 0 {
		count = 1
	}
	pool := append([]DropEntry(nil), drop.Entries...)
	result := make([]DropEntry, 0, count)
	for i := int32(0); i < count && len(pool) > 0; i++ {
		total := int32(0)
		for _, entry := range pool {
			if entry.Weight > 0 {
				total += entry.Weight
			}
		}
		index := 0
		if total > 0 {
			roll := int32(rand.Intn(int(total)))
			for j, entry := range pool {
				roll -= entry.Weight
				if roll < 0 {
					index = j
					break
				}
			}
		}
		result = append(result, pool[index])
		if drop.Exclusive {
			pool = append(pool[:index], pool[index+1:]...)
		}
	}
	return result
}

func parseTasks(asset []byte) (map[int32]Task, error) {
	records, err := assetCSV(asset, "TaskTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[int32]Task)
	for _, row := range records[3:] {
		if len(row) < 40 {
			continue
		}
		task := Task{
			ID:           number(row[0]),
			Type:         number(row[1]),
			ShowType:     number(row[2]),
			ClientType:   number(row[3]),
			GroupType:    number(row[4]),
			Init:         number(row[6]) == 1,
			FinishCount:  number(row[21]),
			PrizeID:      number(row[27]),
			ExtraPrizeID: number(row[28]),
			NextTask:     numbers(row[17]),
		}
		for i := 0; i < len(task.FinishParams); i++ {
			task.FinishParams[i] = number(row[22+i])
		}
		if task.ID != 0 {
			result[task.ID] = task
		}
	}
	return result, nil
}

func parseDrops(asset []byte) (map[int32]Drop, error) {
	records, err := assetCSV(asset, "DropTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[int32]Drop)
	for _, row := range records[3:] {
		if len(row) < 6 {
			continue
		}
		drop := Drop{ID: number(row[0]), Type: number(row[2]), Count: number(row[4]), Exclusive: number(row[5]) == 1}
		for _, raw := range strings.Split(row[3], "|") {
			parts := strings.Split(raw, "#")
			if len(parts) < 2 {
				continue
			}
			entry := DropEntry{ItemID: number(parts[0]), Min: number(parts[1])}
			if len(parts) > 2 {
				entry.Max = number(parts[2])
			}
			if len(parts) > 3 {
				entry.Weight = number(parts[3])
			}
			if entry.Max <= 0 {
				entry.Max = entry.Min
			}
			drop.Entries = append(drop.Entries, entry)
		}
		if drop.ID != 0 {
			result[drop.ID] = drop
		}
	}
	return result, nil
}

func parseTaskBoxes(asset []byte) (map[string]TaskBox, error) {
	records, err := assetCSV(asset, "TaskBoxTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[string]TaskBox)
	for _, row := range records[3:] {
		if len(row) < 4 {
			continue
		}
		box := TaskBox{GroupType: number(row[0]), BoxID: number(row[1]), NeedBoxItemNum: number(row[2]), PrizeID: number(row[3])}
		result[boxKey(box.GroupType, box.BoxID)] = box
	}
	return result, nil
}

func parseItemDetails(asset []byte) (map[int32]ItemDetail, error) {
	records, err := assetCSV(asset, "ItemTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[int32]ItemDetail)
	for _, row := range records[3:] {
		if len(row) >= 4 {
			detail := ItemDetail{ID: number(row[0]), Type: number(row[2]), Quality: number(row[3])}
			result[detail.ID] = detail
		}
	}
	return result, nil
}

func parseBattlePassRewards(asset []byte) (map[string]BattlePassReward, error) {
	records, err := assetCSV(asset, "BattlePassTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[string]BattlePassReward)
	for _, row := range records[3:] {
		if len(row) < 14 {
			continue
		}
		reward := BattlePassReward{
			ID:         number(row[0]),
			SeasonID:   number(row[1]),
			CoinNum:    number(row[2]),
			Prize:      itemInfos(row[10]),
			ExtraPrize: itemInfos(row[11]),
			HeroID:     number(row[12]),
		}
		if reward.SeasonID != 0 && reward.CoinNum != 0 {
			result[battlePassKey(reward.SeasonID, reward.CoinNum)] = reward
		}
	}
	return result, nil
}

func parseLegendRewards(asset []byte) (map[string]LegendReward, error) {
	records, err := assetCSV(asset, "LegendTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[string]LegendReward)
	for _, row := range records[3:] {
		if len(row) < 11 {
			continue
		}
		reward := LegendReward{
			ID:       number(row[0]),
			CupNum:   number(row[1]),
			BoxItems: itemInfos(row[7]),
			SeasonID: number(row[10]),
		}
		if reward.SeasonID != 0 {
			result[battlePassKey(reward.SeasonID, reward.CupNum)] = reward
		}
	}
	return result, nil
}

func parseRandShops(asset []byte) (map[int32]RandShop, error) {
	records, err := assetCSV(asset, "RandShopTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[int32]RandShop)
	for _, row := range records[3:] {
		if len(row) < 6 {
			continue
		}
		shop := RandShop{
			ID:              number(row[0]),
			Positions:       numbers(row[2]),
			DayCDRefreshNum: numbers(row[5]),
		}
		if shop.ID != 0 {
			result[shop.ID] = shop
		}
	}
	return result, nil
}

func parseRandShopPositions(asset []byte) (map[int32]RandShopPosition, error) {
	records, err := assetCSV(asset, "RandShopPositionTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[int32]RandShopPosition)
	for _, row := range records[3:] {
		if len(row) < 7 {
			continue
		}
		position := RandShopPosition{
			ID:             number(row[0]),
			Group:          number(row[1]),
			ReplaceGroup:   number(row[2]),
			ReplaceNeedNum: number(row[3]),
			ConditionScore: number(row[4]),
			ConditionLevel: number(row[5]),
			ConditionRound: number(row[6]),
		}
		if position.ID != 0 {
			result[position.ID] = position
		}
	}
	return result, nil
}

func parseRandShopItems(asset []byte) (map[int32]RandShopItem, error) {
	records, err := assetCSV(asset, "RandShopItemTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[int32]RandShopItem)
	for _, row := range records[3:] {
		if len(row) < 10 {
			continue
		}
		item := RandShopItem{
			ID:       number(row[0]),
			Group:    number(row[1]),
			Cost:     dropItems(row[2]),
			Give:     dropItems(row[3]),
			BuyNum:   number(row[4]),
			Weight:   number(row[5]),
			MinScore: number(row[8]),
			MaxScore: number(row[9]),
		}
		if item.ID != 0 {
			result[item.ID] = item
		}
	}
	return result, nil
}

func parseRecharges(asset []byte) (map[int32]Recharge, error) {
	records, err := assetCSV(asset, "RechargeTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[int32]Recharge)
	for _, row := range records[3:] {
		if len(row) < 12 {
			continue
		}
		recharge := Recharge{
			ID:             number(row[0]),
			Money:          number(row[2]),
			FirstPrize:     dropItems(row[4]),
			Prize:          dropItems(row[5]),
			LimitMaxNum:    number(row[6]),
			LimitMaxDayNum: number(row[7]),
			ExtraType:      number(row[9]),
			ExtraParam1:    number(row[10]),
			ExtraParam2:    number(row[11]),
		}
		if recharge.ID != 0 {
			result[recharge.ID] = recharge
		}
	}
	return result, nil
}

func parseCostGets(asset []byte) (map[int32]CostGet, error) {
	records, err := assetCSV(asset, "CostGetTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[int32]CostGet)
	for _, row := range records[3:] {
		if len(row) < 4 {
			continue
		}
		costGet := CostGet{
			ID:        number(row[0]),
			Cost:      itemInfos(row[1]),
			Get:       itemInfos(row[2]),
			DayMaxNum: number(row[3]),
		}
		if costGet.ID != 0 {
			result[costGet.ID] = costGet
		}
	}
	return result, nil
}

func parseLuckyGiftSelects(asset []byte) (map[int32]LuckyGiftSelect, error) {
	records, err := assetCSV(asset, "LuckyGiftSelectTableData")
	if err != nil {
		return nil, err
	}
	result := make(map[int32]LuckyGiftSelect)
	for _, row := range records[3:] {
		if len(row) < 3 {
			continue
		}
		gift := LuckyGiftSelect{
			ID:    number(row[0]),
			Prize: seasonItems(row[1]),
			Limit: number(row[2]),
		}
		if gift.ID != 0 {
			result[gift.ID] = gift
		}
	}
	return result, nil
}

func assetCSV(asset []byte, name string) ([][]string, error) {
	var root any
	if err := json.Unmarshal(asset, &root); err != nil {
		return nil, fmt.Errorf("decode %s asset: %w", name, err)
	}
	text, ok := findAssetText(root, name)
	if !ok {
		return nil, fmt.Errorf("%s text not found", name)
	}
	records, err := csv.NewReader(bytes.NewBufferString(text)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse %s csv: %w", name, err)
	}
	return records, nil
}

func findAssetText(value any, name string) (string, bool) {
	array, ok := value.([]any)
	if !ok {
		return "", false
	}
	for i := 0; i+1 < len(array); i++ {
		if itemName, ok := array[i].(string); ok && itemName == name {
			if text, ok := array[i+1].(string); ok {
				return text, true
			}
		}
	}
	for _, child := range array {
		if text, ok := findAssetText(child, name); ok {
			return text, true
		}
	}
	return "", false
}

func number(value string) int32 {
	parsed, _ := strconv.ParseInt(strings.TrimSpace(value), 10, 32)
	return int32(parsed)
}

func numbers(value string) []int32 {
	fields := strings.FieldsFunc(value, func(r rune) bool {
		return r == '\n' || r == '\r' || r == '|' || r == ',' || r == '#'
	})
	result := make([]int32, 0, len(fields))
	for _, field := range fields {
		if value := number(field); value != 0 {
			result = append(result, value)
		}
	}
	return result
}

func itemInfos(value string) []ItemInfo {
	fields := strings.FieldsFunc(value, func(r rune) bool {
		return r == '\n' || r == '\r' || r == '|'
	})
	result := make([]ItemInfo, 0, len(fields))
	for _, field := range fields {
		field = strings.TrimSpace(field)
		parts := strings.Split(field, "#")
		if len(parts) < 2 {
			parts = strings.Split(field, ",")
		}
		if len(parts) < 2 {
			continue
		}
		item := ItemInfo{ItemID: number(parts[0]), ItemNum: number(parts[1])}
		if item.ItemID != 0 && item.ItemNum != 0 {
			result = append(result, item)
		}
	}
	return result
}

func dropItems(value string) []DropItem {
	fields := strings.FieldsFunc(value, func(r rune) bool {
		return r == '\n' || r == '\r' || r == '|'
	})
	result := make([]DropItem, 0, len(fields))
	for _, field := range fields {
		field = strings.TrimSpace(field)
		parts := strings.Split(field, "#")
		if len(parts) < 3 {
			parts = strings.Split(field, ",")
		}
		if len(parts) < 3 {
			continue
		}
		item := DropItem{DropType: number(parts[0]), DropID: number(parts[1]), DropNum: number(parts[2])}
		if item.DropID != 0 && item.DropNum != 0 {
			result = append(result, item)
		}
	}
	return result
}

func seasonItems(value string) []SeasonItem {
	fields := strings.FieldsFunc(value, func(r rune) bool {
		return r == '\n' || r == '\r' || r == '|' || r == ',' || r == '#'
	})
	result := make([]SeasonItem, 0, len(fields))
	for i := 0; i+2 < len(fields); i += 3 {
		item := SeasonItem{ItemID: number(fields[i]), ItemNum: number(fields[i+1]), Season: number(fields[i+2])}
		if item.ItemID != 0 && item.ItemNum != 0 {
			result = append(result, item)
		}
	}
	return result
}

func boxKey(groupType, boxID int32) string {
	return strconv.FormatInt(int64(groupType), 10) + "_" + strconv.FormatInt(int64(boxID), 10)
}

func battlePassKey(seasonID, coinNum int32) string {
	return strconv.FormatInt(int64(seasonID), 10) + "_" + strconv.FormatInt(int64(coinNum), 10)
}
