package service

import (
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"
	"github.com/soorimess/JJE/pkg/logger"
	"github.com/soorimess/JJE/pkg/queue"
)

type QueueProducer struct {
	js nats.JetStreamContext
}

func NewQueueProducer(js nats.JetStreamContext) (*QueueProducer, error) {
	_, err := js.AddStream(&nats.StreamConfig{
		Name:     queue.StreamName,
		Subjects: []string{"eval.>"},
	})
	if err != nil {
		return nil, fmt.Errorf("create stream: %w", err)
	}
	logger.Log.Infow("NATS JetStream stream ready", "stream", queue.StreamName)
	return &QueueProducer{js: js}, nil
}

func (p *QueueProducer) Publish(evalID, evalType string) error {
	msg := queue.TaskMessage{EvaluationID: evalID, Type: evalType}
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal task: %w", err)
	}

	subject := queue.SubjectSingle
	switch evalType {
	case "chain", "chain_end_only":
		subject = queue.SubjectChain
	}

	if _, err := p.js.Publish(subject, data); err != nil {
		return fmt.Errorf("publish to %s: %w", subject, err)
	}
	logger.Log.Infow("task published", "evaluation_id", evalID, "subject", subject)
	return nil
}
