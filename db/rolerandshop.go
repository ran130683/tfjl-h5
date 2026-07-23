package db

import (
	"context"
	"tfjl-h5/models"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (manager *dbManager) SetRoleRandShopCollection(collection string) {
	manager.RoleRandShopCollection = manager.TFJLDatabase.Collection(collection)
	logrus.Info("Set Collection:RoleRandShopCollection success!")
}

func (manager *dbManager) FindRoleRandShop(roleID int64, shopID int32) (models.RoleRandShop, error) {
	var result models.RoleRandShop
	err := manager.RoleRandShopCollection.FindOne(context.Background(), bson.M{
		"role_id": roleID,
		"shop_id": shopID,
	}).Decode(&result)
	return result, err
}

func (manager *dbManager) UpsertRoleRandShop(data models.RoleRandShop) (*mongo.UpdateResult, error) {
	filter := bson.M{"role_id": data.RoleID, "shop_id": data.ShopID}
	update := bson.M{"$set": bson.M{
		"role_id":         data.RoleID,
		"shop_id":         data.ShopID,
		"daily_date":      data.DailyDate,
		"positions":       data.Positions,
		"day_refresh_num": data.DayRefreshNum,
		"day_cd_time":     data.DayCDTime,
	}}
	opts := options.Update().SetUpsert(true)
	return manager.RoleRandShopCollection.UpdateOne(context.Background(), filter, update, opts)
}

func (manager *dbManager) DeleteRoleRandShopByRoleID(roleID int64) (*mongo.DeleteResult, error) {
	return manager.RoleRandShopCollection.DeleteMany(context.Background(), bson.M{"role_id": roleID})
}
