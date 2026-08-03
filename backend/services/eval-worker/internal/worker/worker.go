package worker

import (
	"context"
	"encoding/json"

	"time"

	"github.com/nats-io/nats.go"

	"github.com/soorimess/JJE/pkg/logger"
	"github.com/soorimess/JJE/pkg/queue"
	"github.com/soorimess/JJE/services/eval-worker/internal/pipeline"
)

type Worker struct {
	js       nats.JetStreamContext
	pipeline *pipeline.Pipeline
}

func New(js nats.JetStreamContext, p *pipeline.Pipeline) *Worker {
	return &Worker{js: js, pipeline: p}
}

func (w *Worker) Start(ctx context.Context) error {
	sub, err := w.js.QueueSubscribe(
		"eval.>",
		"eval-workers",
		w.handleMessage(ctx),
		nats.Durable("eval-worker-group"),
		nats.ManualAck(),
		nats.AckWait(10*time.Minute),
		nats.MaxDeliver(2),
	)
	if err != nil {
		return err
	}

	logger.Log.Infow("eval-worker subscribed", "subject", "eval.>")

	<-ctx.Done()
	sub.Unsubscribe()
	return nil
}

func (w *Worker) handleMessage(ctx context.Context) nats.MsgHandler {
	return func(msg *nats.Msg) {
		var task queue.TaskMessage
		if err := json.Unmarshal(msg.Data, &task); err != nil {
			logger.Log.Errorw("failed to unmarshal task", "error", err)
			msg.Nak()
			return
		}

		logger.Log.Infow("processing evaluation", "evaluation_id", task.EvaluationID, "type", task.Type)

		var err error
		switch task.Type {
		case "single_agent":
			err = w.pipeline.RunSingleAgent(ctx, task.EvaluationID)
		case "chain", "chain_end_only":
			err = w.pipeline.RunChainEndOnly(ctx, task.EvaluationID)
		default:
			logger.Log.Warnw("unknown evaluation type", "type", task.Type)
			msg.Ack()
			return
		}

		if err != nil {
			logger.Log.Errorw("evaluation failed", "evaluation_id", task.EvaluationID, "error", err)
			msg.Nak()
			return
		}

		msg.Ack()
		logger.Log.Infow("evaluation completed", "evaluation_id", task.EvaluationID)
	}
}
