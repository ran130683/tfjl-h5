package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type bagItem struct {
	ID     int32 `bson:"id"`
	Type   int32 `bson:"type"`
	Num    int32 `bson:"num"`
	Level  int32 `bson:"level"`
	UUID   int64 `bson:"uuid"`
	RoleID int64 `bson:"role_id"`
}

type itemConfig struct {
	ID   int32 `json:"id"`
	Type int32 `json:"type"`
}

type attrValue struct {
	AttrID int32 `bson:"attr_id"`
	Value  int32 `bson:"value"`
}

func main() {
	roleID := flag.Int64("role-id", 0, "role id")
	deleteMissing := flag.Bool("delete-missing", false, "delete role bag items that are missing from ItemTableData")
	flag.Parse()
	if *roleID == 0 {
		log.Fatal("-role-id is required")
	}

	cfg, err := loadItemConfig("StaticData/ItemTableData.json")
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	cursor, err := client.Database("tfjl").Collection("role_bag_items").Find(ctx, bson.M{"role_id": *roleID}, options.Find().SetSort(bson.M{"id": 1}))
	if err != nil {
		log.Fatal(err)
	}
	defer cursor.Close(ctx)

	var items []bagItem
	if err := cursor.All(ctx, &items); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("role_id=%d bag_items=%d item_config=%d\n", *roleID, len(items), len(cfg))
	var missing []bagItem
	var mismatched []bagItem
	for _, item := range items {
		c, ok := cfg[item.ID]
		if !ok {
			missing = append(missing, item)
			continue
		}
		if c.Type != item.Type {
			mismatched = append(mismatched, item)
		}
	}
	printItems("missing_config", missing)
	printItems("type_mismatch", mismatched)
	printKeyItems(items)
	printKeyAttrs(ctx, client.Database("tfjl"), *roleID)

	if *deleteMissing && len(missing) > 0 {
		ids := make([]int32, 0, len(missing))
		for _, item := range missing {
			ids = append(ids, item.ID)
		}
		result, err := client.Database("tfjl").Collection("role_bag_items").DeleteMany(ctx, bson.M{
			"role_id": *roleID,
			"id":      bson.M{"$in": ids},
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("deleted_missing=%d ids=%v\n", result.DeletedCount, ids)
	}
}

func printKeyItems(items []bagItem) {
	keyIDs := map[int32]string{
		1006: "battle_pass_currency",
		1001: "gold",
		1002: "diamond",
	}
	byID := make(map[int32][]bagItem)
	for _, item := range items {
		if _, ok := keyIDs[item.ID]; ok {
			byID[item.ID] = append(byID[item.ID], item)
		}
	}
	fmt.Println("key_items:")
	for id, name := range keyIDs {
		total := int32(0)
		for _, item := range byID[id] {
			total += item.Num
		}
		fmt.Printf("  id=%d name=%s total_num=%d rows=%d\n", id, name, total, len(byID[id]))
	}
}

func printKeyAttrs(ctx context.Context, db *mongo.Database, roleID int64) {
	keyAttrs := map[int32]string{
		20: "score",
		21: "max_score",
		33: "battle_pass_active",
		44: "battlepass_select_purple",
		59: "battlepass_select_gold",
	}
	cursor, err := db.Collection("role_attr_value_items").Find(ctx, bson.M{
		"role_id": roleID,
		"attr_id": bson.M{"$in": []int32{20, 21, 33, 44, 59}},
	}, options.Find().SetSort(bson.M{"attr_id": 1}))
	if err != nil {
		fmt.Printf("key_attrs_error=%v\n", err)
		return
	}
	defer cursor.Close(ctx)
	var attrs []attrValue
	if err := cursor.All(ctx, &attrs); err != nil {
		fmt.Printf("key_attrs_error=%v\n", err)
		return
	}
	values := make(map[int32]int32, len(attrs))
	for _, attr := range attrs {
		values[attr.AttrID] = attr.Value
	}
	fmt.Println("key_attrs:")
	for id, name := range keyAttrs {
		fmt.Printf("  attr_id=%d name=%s value=%d\n", id, name, values[id])
	}
}

func loadItemConfig(path string) (map[int32]itemConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var raw map[string]itemConfig
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	cfg := make(map[int32]itemConfig, len(raw))
	for key, item := range raw {
		id, err := strconv.Atoi(key)
		if err != nil {
			return nil, fmt.Errorf("invalid item key %q: %w", key, err)
		}
		item.ID = int32(id)
		cfg[int32(id)] = item
	}
	return cfg, nil
}

func printItems(name string, items []bagItem) {
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	fmt.Printf("%s=%d\n", name, len(items))
	for _, item := range items {
		fmt.Printf("  id=%d type=%d num=%d level=%d uuid=%d\n", item.ID, item.Type, item.Num, item.Level, item.UUID)
	}
}
