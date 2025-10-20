package main

import (
	"context"
	"log"
	"net"
	"sync"

	"google.golang.org/grpc"
	pb "kv-service/proto/kvstore"
)

// Simple in-memory key-value store with thread safety
type kvStore struct {
	pb.UnimplementedKVStoreServer
	mu   sync.RWMutex
	data map[string]string
}

func (s *kvStore) Set(ctx context.Context, req *pb.SetRequest) (*pb.SetResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[req.Key] = req.Value
	log.Printf("Set: key %s = value %s", req.Key, req.Value)

	return &pb.SetResponse{Success: true, Message: "ok"}, nil
}

func (s *kvStore) Get(ctx context.Context, req *pb.GetRequest) (*pb.GetResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	value, exists := s.data[req.Key]

	log.Printf("Get: key %s | exists %t value %s", req.Key, exists, value)

	if !exists {
		return &pb.GetResponse{Found: false, Message: "not found"}, nil
	}

	return &pb.GetResponse{Found: true, Value: value, Message: "ok"}, nil
}

func (s *kvStore) Delete(ctx context.Context, req *pb.DeleteRequest) (*pb.DeleteResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.data[req.Key]

	log.Printf("Delete: key %s | exists %t", req.Key, exists)

	if !exists {
		return &pb.DeleteResponse{Success: false, Message: "not found"}, nil
	}

	delete(s.data, req.Key)

	return &pb.DeleteResponse{Success: true, Message: "ok"}, nil
}

func main() {
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterKVStoreServer(grpcServer, &kvStore{data: make(map[string]string)})

	log.Println("KV Store running")
	log.Fatal(grpcServer.Serve(listener))
}
