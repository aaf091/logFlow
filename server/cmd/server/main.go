package main

import (
	"log"
	"net"
	"net/http"

	"github.com/logflow/server/internal/api"
	"github.com/logflow/server/internal/dashboard"
	"github.com/logflow/server/internal/ingest"
	pb "github.com/logflow/server/internal/proto"
	"github.com/logflow/server/internal/storage"
	"google.golang.org/grpc"
)

func main() {
	db, err := storage.New("logflow.db")
	if err != nil {
		log.Fatalf("failed to open storage: %v", err)
	}

	logs := make(chan *pb.LogEntry, 1000)

	go func() {
		for entry := range logs {
			log.Printf("[log] host=%s level=%s msg=%s", entry.Host, entry.Level, entry.Message)
			if err := db.Insert(entry); err != nil {
				log.Printf("[storage] insert error: %v", err)
			}
		}
	}()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	grpcServer := grpc.NewServer()
	pb.RegisterLogIngestServer(grpcServer, ingest.NewHandler(logs))

	go func() {
		log.Println("[grpc] listening on :50051")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("grpc serve error: %v", err)
		}
	}()

	mux := http.NewServeMux()
	api.NewHandler(db).RegisterRoutes(mux)
	dashboard.RegisterRoutes(mux)

	log.Println("[api] listening on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("http serve error: %v", err)
	}
}