// pkg/messaging/nats.go
package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/sirupsen/logrus"
	"github.com/Sayeed-H/quicsync/pkg/config"
	"github.com/Sayeed-H/quicsync/pkg/types"
)

type NATSClient struct {
	conn   *nats.Conn
	config config.NATSConfig
	region string
	logger *logrus.Logger
	mu     sync.RWMutex
}

func NewNATSClient(cfg config.NATSConfig, region string, logger *logrus.Logger) (*NATSClient, error) {
	opts := []nats.Option{
		nats.Name(fmt.Sprintf("quicsync-%s", region)),
		nats.ReconnectWait(time.Second * 2),
		nats.MaxReconnects(-1),
	}

	if cfg.Username != "" && cfg.Password != "" {
		opts = append(opts, nats.UserInfo(cfg.Username, cfg.Password))
	}

	if cfg.Token != "" {
		opts = append(opts, nats.Token(cfg.Token))
	}

	conn, err := nats.Connect(nats.DefaultURL, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	client := &NATSClient{
		conn:   conn,
		config: cfg,
		region: region,
		logger: logger,
	}

	return client, nil
}

func (nc *NATSClient) PublishChange(change types.ChangeEvent) error {
	nc.mu.RLock()
	defer nc.mu.RUnlock()

	subject := fmt.Sprintf("%s.changes.%s.%s", nc.config.Subject, change.Region, change.Table)
	data, err := change.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize change event: %w", err)
	}

	return nc.conn.Publish(subject, data)
}

func (nc *NATSClient) PublishBatch(batch types.ReplicationBatch) error {
	nc.mu.RLock()
	defer nc.mu.RUnlock()

	subject := fmt.Sprintf("%s.batches.%s", nc.config.Subject, batch.Region)
	data, err := batch.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize batch: %w", err)
	}

	return nc.conn.Publish(subject, data)
}

func (nc *NATSClient) SubscribeToChanges(table string, handler func(types.ChangeEvent)) error {
	subject := fmt.Sprintf("%s.changes.*.%s", nc.config.Subject, table)
	
	_, err := nc.conn.Subscribe(subject, func(msg *nats.Msg) {
		var change types.ChangeEvent
		if err := change.FromJSON(msg.Data); err != nil {
			nc.logger.Errorf("Failed to deserialize change event: %v", err)
			return
		}

		// Don't process our own changes
		if change.Region == nc.region {
			return
		}

		handler(change)
	})

	return err
}

func (nc *NATSClient) SubscribeToBatches(handler func(types.ReplicationBatch)) error {
	subject := fmt.Sprintf("%s.batches.*", nc.config.Subject)
	
	_, err := nc.conn.Subscribe(subject, func(msg *nats.Msg) {
		var batch types.ReplicationBatch
		if err := batch.FromJSON(msg.Data); err != nil {
			nc.logger.Errorf("Failed to deserialize batch: %v", err)
			return
		}

		// Don't process our own batches
		if batch.Region == nc.region {
			return
		}

		handler(batch)
	})

	return err
}

func (nc *NATSClient) PublishHealth(health types.HealthStatus) error {
	nc.mu.RLock()
	defer nc.mu.RUnlock()

	subject := fmt.Sprintf("%s.heartbeat.%s", nc.config.Subject, health.Region)
	data, err := health.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize health status: %w", err)
	}

	return nc.conn.Publish(subject, data)
}

func (nc *NATSClient) SubscribeToHealth(handler func(types.HealthStatus)) error {
	subject := fmt.Sprintf("%s.heartbeat.*", nc.config.Subject)
	
	_, err := nc.conn.Subscribe(subject, func(msg *nats.Msg) {
		var health types.HealthStatus
		if err := health.FromJSON(msg.Data); err != nil {
			nc.logger.Errorf("Failed to deserialize health status: %v", err)
			return
		}

		handler(health)
	})

	return err
}

func (nc *NATSClient) Close() {
	nc.mu.Lock()
	defer nc.mu.Unlock()
	
	if nc.conn != nil {
		nc.conn.Close()
	}
}

// Helper method to add JSON marshaling to health status
func (hs *types.HealthStatus) ToJSON() ([]byte, error) {
	return json.Marshal(hs)
}

func (hs *types.HealthStatus) FromJSON(data []byte) error {
	return json.Unmarshal(data, hs)
}