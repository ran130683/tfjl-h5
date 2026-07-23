package db

import (
	"context"
	"sync/atomic"
	"tfjl-h5/protocols"
	"time"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var generatedItemUUID int64

func (manager *dbManager) SetRoleBagItemsCollection(collection string) {
	manager.RoleBagItemsCollection = manager.TFJLDatabase.Collection(collection)
	logrus.Info("Set Collection:RoleBagItemsCollection success!")
}

func (manager *dbManager) FindCarSkinByItemID(roleID int64, itemID int32, opts ...*options.FindOneOptions) protocols.T_Role_Item {
	filter := bson.M{"role_id": roleID, "id": itemID}
	var result protocols.T_Role_Item
	err := manager.RoleBagItemsCollection.FindOne(context.Background(), filter, opts...).Decode(&result)
	if err != nil {
		return protocols.T_Role_Item{}
	}
	return result
}

func (manager *dbManager) FindRoleBagItemByItemID(roleID int64, itemID int32, opts ...*options.FindOneOptions) protocols.T_Role_Item {
	filter := bson.M{"role_id": roleID, "id": itemID}
	var result protocols.T_Role_Item
	if err := manager.RoleBagItemsCollection.FindOne(context.Background(), filter, opts...).Decode(&result); err != nil {
		return protocols.T_Role_Item{}
	}
	return result
}

func (manager *dbManager) ChangeRoleBagItemNumByItemID(roleID int64, itemID int32, delta int32) (protocols.T_Role_Item, error) {
	filter := bson.M{"role_id": roleID, "id": itemID}
	update := bson.M{"$inc": bson.M{"num": delta}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var result protocols.T_Role_Item
	err := manager.RoleBagItemsCollection.FindOneAndUpdate(context.Background(), filter, update, opts).Decode(&result)
	return result, err
}

// AwardHeroFragments persists fragments and unlocks the hero at ten fragments.
func (manager *dbManager) AwardHeroFragments(roleID int64, heroID int32, amount int32) ([]protocols.T_Role_Item, error) {
	fragment, err := manager.ChangeRoleBagItemNumByItemID(roleID, 10000+heroID, amount)
	if err != nil {
		return nil, err
	}
	changed := []protocols.T_Role_Item{fragment}
	if fragment.ItemNum < 10 {
		return changed, nil
	}

	owned := manager.FindRoleBagItemByItemID(roleID, heroID)
	if owned != (protocols.T_Role_Item{}) {
		return changed, nil
	}

	var hero protocols.T_Role_Item
	err = manager.RoleBagItemsCollection.FindOne(context.Background(), bson.M{
		"role_id": bson.M{"$ne": roleID},
		"id":      heroID,
		"type":    2,
	}).Decode(&hero)
	if err != nil {
		return changed, err
	}
	hero.RoleID = roleID
	hero.ItemNum = 1
	hero.ItemLevel = 1
	hero.ItemExp = 0
	if _, err = manager.RoleBagItemsCollection.InsertOne(context.Background(), hero); err != nil {
		return changed, err
	}
	return append(changed, hero), nil
}

// AwardConfiguredItem adds an item from the client configuration to a role.
// Card rewards unlock a missing card; duplicate cards become fragments.
func (manager *dbManager) AwardConfiguredItem(roleID int64, itemID, itemType, amount int32) ([]protocols.T_Role_Item, error) {
	if amount <= 0 {
		return nil, nil
	}
	current := manager.FindRoleBagItemByItemID(roleID, itemID)
	if current != (protocols.T_Role_Item{}) {
		if itemType == 2 {
			return manager.AwardHeroFragments(roleID, itemID, amount)
		}
		changed, err := manager.ChangeRoleBagItemNumByItemID(roleID, itemID, amount)
		if err != nil {
			return nil, err
		}
		return []protocols.T_Role_Item{changed}, nil
	}

	var item protocols.T_Role_Item
	err := manager.RoleBagItemsCollection.FindOne(context.Background(), bson.M{
		"role_id": bson.M{"$ne": roleID}, "id": itemID,
	}).Decode(&item)
	if err != nil && err != mongo.ErrNoDocuments {
		return nil, err
	}
	item.RoleID = roleID
	item.ItemID = itemID
	item.ItemType = itemType
	item.ItemUUID = time.Now().UnixNano() + atomic.AddInt64(&generatedItemUUID, 1)
	item.CreateTime = int32(time.Now().Unix())
	item.ItemNum = amount
	if itemType == 2 {
		item.ItemNum = 1
		item.ItemLevel = 1
	}
	if _, err = manager.RoleBagItemsCollection.InsertOne(context.Background(), item); err != nil {
		return nil, err
	}
	changed := []protocols.T_Role_Item{item}
	if itemType == 2 && amount > 1 {
		fragments, fragmentErr := manager.AwardHeroFragments(roleID, itemID, amount-1)
		if fragmentErr != nil {
			return changed, fragmentErr
		}
		changed = append(changed, fragments...)
	}
	return changed, nil
}

func (manager *dbManager) FindRoleBagItemsByType(roleID int64, itemType int32, result *[]protocols.T_Role_Item, opts ...*options.FindOptions) error {
	filter := bson.M{"role_id": roleID, "type": itemType}
	return manager.FindRoleBagItems(filter, result, opts...)
}

func (manager *dbManager) FindRoleBagItemsByUUID(roleID int64, uuid int64, result *[]protocols.T_Role_Item, opts ...*options.FindOptions) error {
	filter := bson.M{"role_id": roleID, "uuid": uuid}
	return manager.FindRoleBagItems(filter, result, opts...)
}

func (manager *dbManager) FindRoleBagItemsByRoleID(roleID int64, result *[]protocols.T_Role_Item, opts ...*options.FindOptions) error {
	filter := bson.M{"role_id": roleID}
	return manager.FindRoleBagItems(filter, result, opts...)
}

func (manager *dbManager) FindRoleBagItems(filter bson.M, result *[]protocols.T_Role_Item, opts ...*options.FindOptions) error {
	cursor, err := manager.RoleBagItemsCollection.Find(context.Background(), filter, opts...)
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

func (manager *dbManager) UpdateRoleBagItemLevel(roleID int64, itemUUID int64) (*mongo.UpdateResult, error) {
	filter := bson.M{"role_id": roleID, "uuid": itemUUID}
	update := bson.M{"$inc": bson.M{"level": 1}}
	return manager.UpdateOneRoleBagItems(filter, update)
}

func (manager *dbManager) UpdateOneRoleBagItems(filter interface{}, update interface{}, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	return manager.RoleBagItemsCollection.UpdateOne(context.Background(), filter, update, opts...)
}

func (manager *dbManager) CreateRoleBagItem(data interface{}, opts ...*options.InsertOneOptions) (*mongo.InsertOneResult, error) {
	return manager.RoleBagItemsCollection.InsertOne(context.Background(), data, opts...)
}

func (manager *dbManager) DeleteRoleBagItemByRoleID(roleID int64) (*mongo.DeleteResult, error) {
	filter := bson.M{"role_id": roleID}
	return manager.RoleBagItemsCollection.DeleteMany(context.Background(), filter)
}
