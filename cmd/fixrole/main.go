package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type roleRecord struct {
	RoleID  int64  `bson:"id"`
	Account string `bson:"account"`
}

type roleInformation struct {
	CooperationDayLeftNum    int32 `bson:"cooperation_day_left_num"`
	CooperationDayWatchAdNum int32 `bson:"cooperation_day_watch_ad_num"`
	CooperationDayNum        int32 `bson:"cooperation_day_num"`
}

func main() {
	account := flag.String("account", "", "account name")
	roleID := flag.Int64("role-id", 0, "role id")
	uri := flag.String("uri", "mongodb://127.0.0.1:27017", "MongoDB URI")
	database := flag.String("db", "tfjl", "database name")
	cooperationBase := flag.Int("cooperation-base", 6, "daily base cooperation count")
	seasonID := flag.Int("season", 32, "legend season id")
	flag.Parse()
	if *account == "" && *roleID == 0 {
		log.Fatal("-account or -role-id is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(*uri))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)

	db := client.Database(*database)
	var role roleRecord
	if *roleID != 0 {
		role.RoleID = *roleID
		role.Account = *account
	} else {
		if err := db.Collection("role").FindOne(ctx, bson.M{"account": *account}).Decode(&role); err != nil {
			log.Fatal(err)
		}
	}

	infoUpdate := bson.M{"$set": bson.M{
		"cooperation_day_left_num":     int32(*cooperationBase),
		"cooperation_day_watch_ad_num": int32(0),
		"cooperation_day_num":          int32(0),
	}}
	if _, err := db.Collection("role_information").UpdateOne(ctx, bson.M{"role_id": role.RoleID}, infoUpdate); err != nil {
		log.Fatal(err)
	}

	now := time.Now()
	begin := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	end := begin.AddDate(0, 1, 0)
	seasonFilter := bson.M{"role_id": role.RoleID, "season_id": int32(*seasonID)}
	seasonUpdate := bson.M{
		"$set": bson.M{
			"season_begin_time": int32(begin.Unix()),
			"season_end_time":   int32(end.Unix()),
		},
		"$setOnInsert": bson.M{
			"_id":       primitive.NewObjectID(),
			"role_id":   role.RoleID,
			"season_id": int32(*seasonID),
		},
	}
	if _, err := db.Collection("role_season_items").UpdateOne(ctx, seasonFilter, seasonUpdate, options.Update().SetUpsert(true)); err != nil {
		log.Fatal(err)
	}

	var info roleInformation
	if err := db.Collection("role_information").FindOne(ctx, bson.M{"role_id": role.RoleID}).Decode(&info); err != nil {
		log.Fatal(err)
	}
	seasonCount, err := db.Collection("role_season_items").CountDocuments(ctx, seasonFilter)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("account=%s role_id=%d cooperation_left=%d cooperation_watch_ad=%d cooperation_day_num=%d season_%d_count=%d\n",
		role.Account, role.RoleID, info.CooperationDayLeftNum, info.CooperationDayWatchAdNum, info.CooperationDayNum, *seasonID, seasonCount)
}
