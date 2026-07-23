package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type role struct {
	RoleID  int64  `bson:"id"`
	Account string `bson:"account"`
}

func main() {
	account := flag.String("account", "", "account to reset")
	uri := flag.String("uri", "mongodb://127.0.0.1:27017", "MongoDB URI")
	database := flag.String("db", "tfjl", "database name")
	apply := flag.Bool("apply", false, "apply the reset; without this flag the command is a dry run")
	flag.Parse()

	if *account == "" {
		log.Fatal("-account is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(*uri))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal(err)
	}

	db := client.Database(*database)
	var target role
	if err := db.Collection("role").FindOne(ctx, bson.M{"account": *account}).Decode(&target); err != nil {
		log.Fatalf("find account %q: %v", *account, err)
	}

	bagCount, err := db.Collection("role_bag_items").CountDocuments(ctx, bson.M{"role_id": target.RoleID})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("account=%s role_id=%d bag_items=%d\n", target.Account, target.RoleID, bagCount)
	if !*apply {
		fmt.Println("dry run only; pass -apply after creating a backup")
		return
	}

	if err := resetRole(ctx, db, target.RoleID); err != nil {
		log.Fatal(err)
	}

	bagCount, err = db.Collection("role_bag_items").CountDocuments(ctx, bson.M{"role_id": target.RoleID})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("reset complete: account=%s role_id=%d bag_items=%d\n", target.Account, target.RoleID, bagCount)
}

func resetRole(ctx context.Context, db *mongo.Database, roleID int64) error {
	if _, err := db.Collection("role").UpdateOne(ctx,
		bson.M{"id": roleID},
		bson.M{"$set": bson.M{"level": 1, "battle_array_select_id": 1, "fresh_start": true}},
	); err != nil {
		return fmt.Errorf("reset role: %w", err)
	}

	// Keep identity and timestamps, but reset progression-related role attributes.
	attrValues := map[int32]int32{
		10: 0, 11: 0, 14: 0, 15: 0, 16: 1, 17: 0, 18: 0, 19: 0,
		20: 0, 21: 0, 22: 0, 23: 0, 24: 0, 25: 0, 26: 0, 27: 0,
		28: 0, 29: 0, 30: 0, 31: 0, 32: 0, 33: 0, 34: 0, 35: 0,
		36: 0, 37: 0, 38: 0, 39: 0, 40: 0, 41: 0, 42: 0, 43: 0,
		44: 0, 45: 0, 46: 0, 47: 0, 48: 0, 49: 0, 50: 0, 51: 0,
		52: 0, 53: 0, 54: 0, 55: 0, 56: 0, 57: 0, 58: 0, 59: 0,
		60: 0, 61: 0, 62: 0, 63: 0, 64: 0, 65: 0, 66: 0, 67: 0,
		68: 0, 69: 0, 70: 0, 71: 0, 72: 0, 73: 0, 74: 0,
	}
	models := make([]mongo.WriteModel, 0, len(attrValues))
	for attrID, value := range attrValues {
		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"role_id": roleID, "attr_id": attrID}).
			SetUpdate(bson.M{"$set": bson.M{"value": value}}))
	}
	if _, err := db.Collection("role_attr_value_items").BulkWrite(ctx, models); err != nil {
		return fmt.Errorf("reset role attributes: %w", err)
	}

	starterHeroIDs := []int32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	permanentItemIDs := []int32{1001, 1002, 200, 2003}
	bag := db.Collection("role_bag_items")
	if _, err := bag.DeleteMany(ctx, bson.M{
		"role_id": roleID,
		"$nor": []bson.M{
			{"id": bson.M{"$in": starterHeroIDs}},
			{"type": 1},
			{"id": bson.M{"$in": permanentItemIDs}},
		},
	}); err != nil {
		return fmt.Errorf("remove unlocked bag items: %w", err)
	}
	if _, err := bag.UpdateMany(ctx,
		bson.M{"role_id": roleID, "id": bson.M{"$in": starterHeroIDs}},
		bson.M{"$set": bson.M{"num": 1, "level": 1, "exp": 0}},
	); err != nil {
		return fmt.Errorf("reset starter heroes: %w", err)
	}
	if _, err := bag.UpdateMany(ctx,
		bson.M{"role_id": roleID, "type": 1},
		bson.M{"$set": bson.M{"num": 0, "level": 0, "exp": 0}},
	); err != nil {
		return fmt.Errorf("reset collectible items: %w", err)
	}
	if _, err := bag.UpdateMany(ctx,
		bson.M{"role_id": roleID, "id": bson.M{"$in": []int32{1001, 1002}}},
		bson.M{"$set": bson.M{"num": 0, "level": 1, "exp": 0}},
	); err != nil {
		return fmt.Errorf("reset currencies: %w", err)
	}

	if _, err := db.Collection("role_task_items").UpdateMany(ctx,
		bson.M{"role_id": roleID},
		bson.M{"$set": bson.M{"task_state": 0, "task_count": 0, "task_cd_time": 0, "extra_state": 0}},
	); err != nil {
		return fmt.Errorf("reset tasks: %w", err)
	}
	if _, err := db.Collection("role_task").UpdateMany(ctx,
		bson.M{"role_id": roleID},
		bson.M{"$set": bson.M{"task_state": 0, "task_count": 0, "task_cd_time": 0, "extra_state": 0}},
	); err != nil {
		return fmt.Errorf("reset legacy tasks: %w", err)
	}
	if _, err := db.Collection("role_task_meta").DeleteMany(ctx, bson.M{"role_id": roleID}); err != nil {
		return fmt.Errorf("reset task metadata: %w", err)
	}

	informationReset := bson.M{
		"encourage_num": 0, "encourage_day_num": 0, "encourage_time": 0,
		"cooperation_day_left_num": 6, "cooperation_day_watch_ad_num": 0,
		"support_box_num": 0, "support_box_day_num": 0, "support_box_last_time": 0,
		"cooperation_day_buy_num": 0, "cooperation_day_give_num": 0, "cooperation_day_num": 0,
		"fight_loser_protect_day_num": 0, "fight_loser_dec_score": 0,
		"fight_win_day_num": 0, "fight_win_extra": false,
		"week_card_add_cooperation_extra_num": 0, "cooperation_extra": false,
		"used_cooperation_last_extra_end": false, "day_first_win_num": 0,
		"day_first_is_win": false, "cooper_ad_num": 0, "cooper_ad_round_num": 0,
		"is_get_first_recharge_reward": false, "fight_look_ad_double_count": 0,
		"cooperation_day_help_num": 0,
	}
	if _, err := db.Collection("role_information").UpdateOne(ctx,
		bson.M{"role_id": roleID}, bson.M{"$set": informationReset},
	); err != nil {
		return fmt.Errorf("reset role information: %w", err)
	}

	for _, collection := range []string{
		"role_hero_skin",
		"role_car_link",
		"role_season_items",
		"role_season_forever_score_prize",
		"role_season_score_prize",
		"role_legend_reward",
	} {
		if _, err := db.Collection(collection).DeleteMany(ctx, bson.M{"role_id": roleID}); err != nil {
			return fmt.Errorf("clear %s: %w", collection, err)
		}
	}

	if _, err := db.Collection("room").DeleteMany(ctx, bson.M{"creator_role_id": roleID}); err != nil {
		return fmt.Errorf("clear rooms: %w", err)
	}
	if _, err := db.Collection("fight_items").DeleteMany(ctx, bson.M{"roles": roleID}); err != nil {
		return fmt.Errorf("clear fights: %w", err)
	}

	return nil
}
