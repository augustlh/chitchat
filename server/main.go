package main

import (
	"fmt"
	"sync"

	pb "github.com/augustlh/chitchat/grpc"
)

type Token string

type Server struct {
	pb.UnimplementedChitChatServiceServer

	mu      sync.Mutex
	clients []chan *pb.StreamResponse
	// We use channels to guard against .Send() being called from multiple threads/goroutines
	// Might not be relevant at the moment, but a good practice
}

func (s *Server) Stream(stream pb.ChitChatService_StreamServer) {
}

func (s *Server) Broadcast(message *pb.StreamResponse) {
	s.mu.Lock()
	for _, client := range s.clients {
		//idk
		fmt.Println("gay %v", client)
	}
	s.mu.Unlock()
}

func main() {
}
