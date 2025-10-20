package main

import (
	"context"
	"testing"

	pb "kv-service/proto/kvstore"
)

func TestSetGetDelete(t *testing.T) {
	store := &kvStore{data: make(map[string]string)}
	ctx := context.Background()

	setResp, _ := store.Set(ctx, &pb.SetRequest{Key: "name", Value: "zack123123"})
	if !setResp.Success {
		t.Error("Set failed")
	}

	getResp, _ := store.Get(ctx, &pb.GetRequest{Key: "name"})
	if !getResp.Found || getResp.Value != "zack123123" {
		t.Error("Get failed")
	}

	delResp, _ := store.Delete(ctx, &pb.DeleteRequest{Key: "name"})
	if !delResp.Success {
		t.Error("Delete failed")
	}

	getResp2, _ := store.Get(ctx, &pb.GetRequest{Key: "name"})
	if getResp2.Found {
		t.Error("Key should be deleted")
	}
}

func TestGetNonExistent(t *testing.T) {
	store := &kvStore{data: make(map[string]string)}
	resp, _ := store.Get(context.Background(), &pb.GetRequest{Key: "d0e5-n0t_3x1st"})

	if resp.Found {
		t.Error("Shouldnt find non-existent key")
	}
}

func TestDeleteNonExistent(t *testing.T) {
	store := &kvStore{data: make(map[string]string)}
	resp, _ := store.Delete(context.Background(), &pb.DeleteRequest{Key: "d0e5-n0t_3x1st"})

	if resp.Success {
		t.Error("Shouldnt delete non-existent key")
	}
}
