package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "api-service/proto/kvstore"
)

var kvClient pb.KVStoreClient

func main() {
	grpcAddr := "localhost:50051"
	if addr := os.Getenv("GRPC_SERVER_ADDR"); addr != "" {
		grpcAddr = addr
	}

	conn, err := grpc.Dial(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal("Cannot connect to KV store:", err)
	}

	kvClient = pb.NewKVStoreClient(conn)
	log.Println("Connected to KV")

	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/kv", handleKV)
	http.HandleFunc("/kv/", handleKV)

	log.Println("API running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleKV(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "POST":
		handleSet(w, r)
	case "GET":
		handleGet(w, r)
	case "DELETE":
		handleDelete(w, r)
	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func handleSet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := kvClient.Set(ctx, &pb.SetRequest{Key: req.Key, Value: req.Value})
	if err != nil {
		http.Error(w, `{"error":"set failed"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": resp.Success,
		"message": resp.Message,
	})
}

func handleGet(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/kv/")
	if key == "" || key == "kv" {
		http.Error(w, `{"error":"key required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := kvClient.Get(ctx, &pb.GetRequest{Key: key})
	if err != nil {
		http.Error(w, `{"error":"get failed"}`, http.StatusInternalServerError)
		return
	}

	if !resp.Found {
		w.WriteHeader(http.StatusNotFound)
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"found":   resp.Found,
		"value":   resp.Value,
		"message": resp.Message,
	})
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/kv/")
	if key == "" || key == "kv" {
		http.Error(w, `{"error":"key required"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := kvClient.Delete(ctx, &pb.DeleteRequest{Key: key})
	if err != nil {
		http.Error(w, `{"error":"delete failed"}`, http.StatusInternalServerError)
		return
	}

	if !resp.Success {
		w.WriteHeader(http.StatusNotFound)
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": resp.Success,
		"message": resp.Message,
	})
}
