package db

import (
	"context"
	"tfjl-h5/models"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (manager *dbManager) SetRoleRechargeCollection(collection string) {
	manager.RoleRechargeCollection = manager.TFJLDatabase.Collection(collection)
	logrus.Info("Set Collection:RoleRechargeCollection success!")
}

func (manager *dbManager) FindRoleRechargesByRoleID(roleID int64, result *[]models.RoleRecharge, opts ...*options.FindOptions) error {
	cursor, err := manager.RoleRechargeCollection.Find(context.Background(), bson.M{"role_id": roleID}, opts...)
	if err != nil {
		return err
	}
	defer cursor.Close(context.Background())
	return cursor.All(context.Background(), result)
}

func (manager *dbManager) FindRoleRecharge(roleID int64, rechargeID int32) (models.RoleRecharge, error) {
	var result models.RoleRecharge
	err := manager.RoleRechargeCollection.FindOne(context.Background(), bson.M{
		"role_id": roleID, "recharge_id": rechargeID,
	}).Decode(&result)
	return result, err
}

func (manager *dbManager) IncrementRoleRecharge(roleID int64, rechargeID, count int32, markFirstPrize bool) (models.RoleRecharge, error) {
	if count <= 0 {
		count = 1
	}
	filter := bson.M{"role_id": roleID, "recharge_id": rechargeID}
	set := bson.M{"role_id": roleID, "recharge_id": rechargeID}
	setOnInsert := bson.M{}
	if markFirstPrize {
		set["b_first_prize"] = true
	} else {
		setOnInsert["b_first_prize"] = false
	}
	update := bson.M{
		"$set": set,
		"$inc": bson.M{"total_num": count, "day_num": count},
	}
	if len(setOnInsert) > 0 {
		update["$setOnInsert"] = setOnInsert
	}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	var result models.RoleRecharge
	err := manager.RoleRechargeCollection.FindOneAndUpdate(context.Background(), filter, update, opts).Decode(&result)
	if err == mongo.ErrNoDocuments {
		err = manager.RoleRechargeCollection.FindOne(context.Background(), filter).Decode(&result)
	}
	return result, err
}

func (manager *dbManager) DeleteRoleRechargeByRoleID(roleID int64) (*mongo.DeleteResult, error) {
	return manager.RoleRechargeCollection.DeleteMany(context.Background(), bson.M{"role_id": roleID})
}
