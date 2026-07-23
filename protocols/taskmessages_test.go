package protocols

import (
	"bytes"
	"reflect"
	"testing"
)

func TestTaskProtocolLayouts(t *testing.T) {
	take := C_Role_TakeTask{TaskID: 64003, IsExtra: true}
	if got := len(take.Encode()); got != 5 {
		t.Fatalf("take task request length = %d, want 5", got)
	}
	var decodedTake C_Role_TakeTask
	if err := decodedTake.Decode(bytes.NewBuffer(take.Encode()), 0); err != nil {
		t.Fatal(err)
	}
	if decodedTake != take {
		t.Fatalf("take task round trip = %#v, want %#v", decodedTake, take)
	}

	response := S_Role_TakeTask{
		TaskID: 64003,
		Prize:  []T_Reward{{DropType: 1, DropID: 1002, DropNum: 30}},
	}
	var decodedResponse S_Role_TakeTask
	if err := decodedResponse.Decode(bytes.NewBuffer(response.Encode())); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decodedResponse, response) {
		t.Fatalf("take task response round trip = %#v, want %#v", decodedResponse, response)
	}

	box := C_Role_TakeTaskBox{GroupType: 3, BoxID: 1}
	if got := len(box.Encode()); got != 8 {
		t.Fatalf("task box request length = %d, want 8", got)
	}

	itemRequest := C_Role_Get_Item_Num{ItemID: 1010}
	var decodedItemRequest C_Role_Get_Item_Num
	if err := decodedItemRequest.Decode(bytes.NewBuffer(itemRequest.Encode()), 0); err != nil {
		t.Fatal(err)
	}
	if decodedItemRequest != itemRequest {
		t.Fatalf("get item request round trip = %#v, want %#v", decodedItemRequest, itemRequest)
	}
	itemResponse := S_Role_Get_Item_Num{ItemID: 1010, ItemNum: 0}
	var decodedItemResponse S_Role_Get_Item_Num
	if err := decodedItemResponse.Decode(bytes.NewBuffer(itemResponse.Encode())); err != nil {
		t.Fatal(err)
	}
	if decodedItemResponse != itemResponse {
		t.Fatalf("get item response round trip = %#v, want %#v", decodedItemResponse, itemResponse)
	}

	advert := C_Role_ClientTaskAddAdvert{AdvertID: 5}
	if got := len(advert.Encode()); got != 4 {
		t.Fatalf("advert task request length = %d, want 4", got)
	}
}
