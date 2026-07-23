package db

import (
	"context"
	"tfjl-h5/models"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (manager *dbManager) SetRoleLegendRewardCollection(collection string) {
	manager.RoleLegendRewardCollection = manager.TFJLDatabase.Collection(collection)
	logrus.Info("Set Collection:RoleLegendRewardCollection success!")
}

func (manager *dbManager) FindRoleLegendRewardsByRoleID(roleID int64, result *[]models.RoleLegendReward, opts ...*options.FindOptions) error {
	filter := bson.M{"role_id": roleID}
	cursor, err := manager.RoleLegendRewardCollection.Find(context.Background(), filter, opts...)
	if err != nil {
		return err
	}
	defer cursor.Close(context.Background())
	return cursor.All(context.Background(), result)
}

func (manager *dbManager) FindRoleLegendReward(roleID int64, seasonID, cupNum int32) (models.RoleLegendReward, error) {
	filter := bson.M{"role_id": roleID, "season_id": seasonID, "cup_num": cupNum}
	var result models.RoleLegendReward
	err := manager.RoleLegendRewardCollection.FindOne(context.Background(), filter).Decode(&result)
	return result, err
}

func (manager *dbManager) UpsertRoleLegendReward(data models.RoleLegendReward) (*mongo.UpdateResult, error) {
	filter := bson.M{"role_id": data.RoleID, "season_id": data.SeasonID, "cup_num": data.CupNum}
	update := bson.M{"$set": bson.M{
		"role_id":   data.RoleID,
		"season_id": data.SeasonID,
		"cup_num":   data.CupNum,
		"is_prize":  data.IsPrize,
	}}
	opts := options.Update().SetUpsert(true)
	return manager.RoleLegendRewardCollection.UpdateOne(context.Background(), filter, update, opts)
}

func (manager *dbManager) DeleteRoleLegendRewardByRoleID(roleID int64) (*mongo.DeleteResult, error) {
	return manager.RoleLegendRewardCollection.DeleteMany(context.Background(), bson.M{"role_id": roleID})
}
