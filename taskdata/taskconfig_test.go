package taskdata

import (
	"os"
	"testing"
)

func TestLoadsClientTaskAndRewardTables(t *testing.T) {
	if err := Load(os.DirFS("..")); err != nil {
		t.Fatal(err)
	}
	task, ok := TaskByID(64003)
	if !ok {
		t.Fatal("task 64003 was not loaded")
	}
	if task.Type != 13 || task.FinishCount != 3 || task.PrizeID != 100023 {
		t.Fatalf("unexpected task config: %#v", task)
	}
	rewards, err := ResolveDrop(task.PrizeID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rewards) != 1 || rewards[0].ItemID != 1002 || rewards[0].ItemNum != 30 {
		t.Fatalf("unexpected task reward: %#v", rewards)
	}
	nestedRewards, err := ResolveDrop(4013)
	if err != nil {
		t.Fatal(err)
	}
	if len(nestedRewards) != 1 || nestedRewards[0].ItemID == 4013 || nestedRewards[0].ItemType != 2 || nestedRewards[0].ItemNum != 1 {
		t.Fatalf("unexpected nested drop reward: %#v", nestedRewards)
	}
	box, ok := BoxByID(3, 1)
	if !ok || box.PrizeID != 9000 {
		t.Fatalf("unexpected task box: %#v", box)
	}
	achievement, ok := TaskByID(4102001)
	if !ok || achievement.Type != 27 || achievement.FinishCount != 100 || achievement.PrizeID != 4102001 {
		t.Fatalf("unexpected score achievement: %#v", achievement)
	}
}
