package ingest

import (
	"context"
	"log"

	pb "github.com/logflow/server/internal/proto"
)

type Handler struct {
	pb.UnimplementedLogIngestServer
	logs chan *pb.LogEntry
}

func NewHandler(logs chan *pb.LogEntry) *Handler {
	return &Handler{logs: logs}
}

func (h *Handler) SendLogs(ctx context.Context, batch *pb.LogBatch) (*pb.Ack, error) {
	for _, entry := range batch.Entries {
		h.logs <- entry
	}
	log.Printf("[ingest] received %d logs", len(batch.Entries))
	return &pb.Ack{Success: true, Accepted: uint32(len(batch.Entries))}, nil
}

func (h *Handler) SendLogsStream(stream pb.LogIngest_SendLogsStreamServer) error {
	total := 0
	for {
		batch, err := stream.Recv()
		if err != nil {
			return stream.SendAndClose(&pb.Ack{Success: true, Accepted: uint32(total)})
		}
		for _, entry := range batch.Entries {
			h.logs <- entry
		}
		total += len(batch.Entries)
	}
}
