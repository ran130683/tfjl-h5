package db

import (
	"context"
	"errors"
	"tfjl-h5/models"
	"tfjl-h5/protocols"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (manager *dbManager) SetRoleTaskItemsCollection(collection string) {
	manager.RoleTaskItemsCollection = manager.TFJLDatabase.Collection(collection)
	logrus.Info("Set Collection:RoleTaskItemsCollection success!")
}

func (manager *dbManager) SetRoleTaskMetaCollection(collection string) {
	manager.RoleTaskMetaCollection = manager.TFJLDatabase.Collection(collection)
	logrus.Info("Set Collection:RoleTaskMetaCollection success!")
}

func (manager *dbManager) FindRoleTaskItemByTaskID(roleID int64, taskID int32, opts ...*options.FindOneOptions) protocols.T_Role_SingleTask {
	filter := bson.M{"role_id": roleID, "task_id": taskID}
	var result protocols.T_Role_SingleTask
	err := manager.RoleTaskItemsCollection.FindOne(context.Background(), filter, opts...).Decode(&result)
	if err != nil {
		return protocols.T_Role_SingleTask{}
	}
	return result
}

func (manager *dbManager) FindRoleTaskItemsByRoleID(roleID int64, result *[]protocols.T_Role_SingleTask, opts ...*options.FindOptions) error {
	filter := bson.M{"role_id": roleID}
	return manager.FindRoleTaskItems(filter, result, opts...)
}

func (manager *dbManager) FindRoleTaskItems(filter bson.M, result *[]protocols.T_Role_SingleTask, opts ...*options.FindOptions) error {
	cursor, err := manager.RoleTaskItemsCollection.Find(context.Background(), filter, opts...)
	if err != nil {
		return err
	}
	defer cursor.Close(context.Background())

	// 通过All一次性获取所有结果
	if err = cursor.All(context.Background(), result); err != nil {
		return err
	}

	return nil
}

func (manager *dbManager) InsertOneRoleSingleTask(data protocols.T_Role_SingleTask, opts ...*options.InsertOneOptions) (*mongo.InsertOneResult, error) {
	return manager.RoleTaskItemsCollection.InsertOne(context.Background(), data, opts...)
}

func (manager *dbManager) EnsureRoleTask(roleID int64, taskID int32) (protocols.T_Role_SingleTask, error) {
	filter := bson.M{"role_id": roleID, "task_id": taskID}
	update := bson.M{"$setOnInsert": bson.M{
		"role_id": roleID, "task_id": taskID, "task_state": int32(0),
		"task_count": int32(0), "task_cd_time": int32(0), "extra_state": int32(0),
	}}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	var result protocols.T_Role_SingleTask
	err := manager.RoleTaskItemsCollection.FindOneAndUpdate(context.Background(), filter, update, opts).Decode(&result)
	return result, err
}

func (manager *dbManager) AddRoleTaskCount(roleID int64, taskID, delta, maximum int32) (protocols.T_Role_SingleTask, error) {
	if delta <= 0 {
		return protocols.T_Role_SingleTask{}, errors.New("task count delta must be positive")
	}
	if _, err := manager.EnsureRoleTask(roleID, taskID); err != nil {
		return protocols.T_Role_SingleTask{}, err
	}
	filter := bson.M{"role_id": roleID, "task_id": taskID, "task_state": int32(0)}
	update := bson.M{"$inc": bson.M{"task_count": delta}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var result protocols.T_Role_SingleTask
	if err := manager.RoleTaskItemsCollection.FindOneAndUpdate(context.Background(), filter, update, opts).Decode(&result); err != nil {
		return result, err
	}
	if maximum > 0 && result.TaskCount > maximum {
		result.TaskCount = maximum
		_, err := manager.RoleTaskItemsCollection.UpdateOne(context.Background(), filter, bson.M{"$set": bson.M{"task_count": maximum}})
		return result, err
	}
	return result, nil
}

func (manager *dbManager) SetRoleTaskCountAtLeast(roleID int64, taskID, count, maximum int32) (protocols.T_Role_SingleTask, error) {
	if count < 0 {
		count = 0
	}
	if maximum > 0 && count > maximum {
		count = maximum
	}
	if _, err := manager.EnsureRoleTask(roleID, taskID); err != nil {
		return protocols.T_Role_SingleTask{}, err
	}
	filter := bson.M{"role_id": roleID, "task_id": taskID, "task_state": int32(0)}
	update := bson.M{"$max": bson.M{"task_count": count}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var result protocols.T_Role_SingleTask
	err := manager.RoleTaskItemsCollection.FindOneAndUpdate(context.Background(), filter, update, opts).Decode(&result)
	return result, err
}

func (manager *dbManager) ClaimRoleTask(roleID int64, taskID, requiredCount int32) (protocols.T_Role_SingleTask, error) {
	filter := bson.M{
		"role_id": roleID, "task_id": taskID, "task_state": int32(0),
		"task_count": bson.M{"$gte": requiredCount},
	}
	update := bson.M{"$set": bson.M{"task_state": int32(1)}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var result protocols.T_Role_SingleTask
	err := manager.RoleTaskItemsCollection.FindOneAndUpdate(context.Background(), filter, update, opts).Decode(&result)
	return result, err
}

func (manager *dbManager) RestoreRoleTask(roleID int64, taskID int32) error {
	_, err := manager.RoleTaskItemsCollection.UpdateOne(context.Background(),
		bson.M{"role_id": roleID, "task_id": taskID, "task_state": int32(1)},
		bson.M{"$set": bson.M{"task_state": int32(0)}},
	)
	return err
}

func (manager *dbManager) ResetRoleTasks(roleID int64, taskIDs []int32) error {
	if len(taskIDs) == 0 {
		return nil
	}
	_, err := manager.RoleTaskItemsCollection.UpdateMany(context.Background(),
		bson.M{"role_id": roleID, "task_id": bson.M{"$in": taskIDs}},
		bson.M{"$set": bson.M{"task_state": int32(0), "task_count": int32(0), "task_cd_time": int32(0), "extra_state": int32(0)}},
	)
	return err
}

func (manager *dbManager) CountRoleTasks(roleID int64) (int64, error) {
	return manager.RoleTaskItemsCollection.CountDocuments(context.Background(), bson.M{"role_id": roleID})
}

func (manager *dbManager) EnsureRoleTaskMeta(roleID int64, dailyDate string, randTasks map[string]int32) (models.RoleTaskMeta, bool, error) {
	filter := bson.M{"role_id": roleID}
	update := bson.M{"$setOnInsert": bson.M{
		"role_id": roleID, "daily_date": dailyDate, "rand_tasks": randTasks, "claimed_boxes": bson.M{},
	}}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	var result models.RoleTaskMeta
	if err := manager.RoleTaskMetaCollection.FindOneAndUpdate(context.Background(), filter, update, opts).Decode(&result); err != nil {
		return result, false, err
	}
	return result, result.DailyDate != dailyDate, nil
}

func (manager *dbManager) ResetRoleTaskMetaDay(roleID int64, dailyDate string) (models.RoleTaskMeta, error) {
	filter := bson.M{"role_id": roleID}
	update := bson.M{"$set": bson.M{"daily_date": dailyDate, "claimed_boxes": bson.M{}}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var result models.RoleTaskMeta
	err := manager.RoleTaskMetaCollection.FindOneAndUpdate(context.Background(), filter, update, opts).Decode(&result)
	return result, err
}

func (manager *dbManager) ClaimRoleTaskBox(roleID int64, key string) (models.RoleTaskMeta, error) {
	field := "claimed_boxes." + key
	filter := bson.M{"role_id": roleID, field: bson.M{"$ne": true}}
	update := bson.M{"$set": bson.M{field: true}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var result models.RoleTaskMeta
	err := manager.RoleTaskMetaCollection.FindOneAndUpdate(context.Background(), filter, update, opts).Decode(&result)
	return result, err
}

func (manager *dbManager) RestoreRoleTaskBox(roleID int64, key string) error {
	_, err := manager.RoleTaskMetaCollection.UpdateOne(context.Background(),
		bson.M{"role_id": roleID}, bson.M{"$unset": bson.M{"claimed_boxes." + key: ""}},
	)
	return err
}

func (manager *dbManager) DeleteRoleTaskItemsByRoleID(roleID int64) (*mongo.DeleteResult, error) {
	filter := bson.M{"role_id": roleID}
	return manager.RoleTaskItemsCollection.DeleteMany(context.Background(), filter)
}
