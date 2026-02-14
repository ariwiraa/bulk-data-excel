package queue

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ariwiraa/bulk-data-excel/internal/core/domain"
	"github.com/hibiken/asynq"
)

const (
	TypeProcessExcel = "task:process_excel"
)

type Client struct {
	client *asynq.Client
}

func NewClient(redisAddr string, redisPassword string) *Client {
	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     redisAddr,
		Password: redisPassword,
	})

	return &Client{client: client}
}

func (c *Client) EnqueueProcessExcel(ctx context.Context, payload *domain.ProcessExcelTaskPayload) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	task := asynq.NewTask(TypeProcessExcel, payloadBytes)

	_, err = c.client.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to enqueue task: %w", err)
	}

	return nil
}

func (c *Client) Close() error {
	return c.client.Close()
}
