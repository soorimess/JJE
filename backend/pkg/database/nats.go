package database

import (
	"fmt"

	"github.com/nats-io/nats.go"
	"github.com/soorimess/JJE/pkg/config"
	"github.com/soorimess/JJE/pkg/logger"
)

func NewNATSConnection(cfg config.NATSConfig) (*nats.Conn, error) {
	nc, err := nats.Connect(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("connect nats: %w", err)
	}

	logger.Log.Infow("connected to NATS", "url", cfg.URL)
	return nc, nil
}

func NewJetStream(nc *nats.Conn) (nats.JetStreamContext, error) {
	js, err := nc.JetStream()
	if err != nil {
		return nil, fmt.Errorf("create jetstream context: %w", err)
	}
	return js, nil
}
