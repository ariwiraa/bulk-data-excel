package worker

import (
	"github.com/ariwiraa/bulk-data-excel/internal/adapter/queue"
	"github.com/hibiken/asynq"
)

type Server struct {
	server    *asynq.Server
	mux       *asynq.ServeMux
	processor *ExcelProcessor
}

func NewServer(redisAddr string, redisPassword string, concurrency int, processor *ExcelProcessor) *Server {
	server := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     redisAddr,
			Password: redisPassword,
		},
		asynq.Config{
			Concurrency: concurrency,
		},
	)

	mux := asynq.NewServeMux()

	return &Server{
		server:    server,
		mux:       mux,
		processor: processor,
	}
}

func (s *Server) RegisterHandlers() {
	// Wrap processor with logging middleware
	middleware := NewLoggingMiddleware(s.processor)
	s.mux.Handle(queue.TypeProcessExcel, middleware)
}

func (s *Server) Start() error {
	return s.server.Start(s.mux)
}

func (s *Server) Shutdown() {
	s.server.Shutdown()
}
