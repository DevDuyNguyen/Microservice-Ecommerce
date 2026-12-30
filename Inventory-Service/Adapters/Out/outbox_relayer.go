package OutputAdapters

import (
	"Inventory-Service/Adapters/Out/InventoryDB"
	MyLogger "Inventory-Service/helpers/Logger"
	"context"
	"database/sql"
	"errors"
	"log"
	"time"
)

const relayInterval = time.Second
const relayBatchSize = 50

// OutboxRelayer moves messages from table relay_event_message to RabbitMQ.
// A message can be published twice (crash before Commit), so consumers must be idempotent.
type OutboxRelayer struct {
	db        *sql.DB
	queries   *InventoryDB.Queries
	publisher *RabbitMQPublisher
	logger    MyLogger.LoggerI
}

func NewOutboxRelayer(dbMgr *DatabaseManager, publisher *RabbitMQPublisher, logger MyLogger.LoggerI) *OutboxRelayer {
	if dbMgr == nil || dbMgr.GetDBConnection() == nil {
		log.Panic("Database connection is not provided")
	}
	if publisher == nil {
		log.Panic("RabbitMQPublisher is not provided")
	}
	if logger == nil {
		log.Panic("Logger is not provided")
	}
	db := dbMgr.GetDBConnection()
	return &OutboxRelayer{db: db, queries: InventoryDB.New(db), publisher: publisher, logger: logger}
}

// Run blocks until ctx is done, run it in a goroutine
func (r *OutboxRelayer) Run(ctx context.Context) {
	defer r.publisher.Close()
	ticker := time.NewTicker(relayInterval)
	defer ticker.Stop()
	for {
		if err := r.relay(ctx); err != nil && ctx.Err() == nil {
			r.logger.PrintError(err.Error(), map[string]string{"location": "OutboxRelayer.relay()"})
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (r *OutboxRelayer) relay(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // does nothing after a successful Commit
	q := r.queries.WithTx(tx)

	messages, err := q.GetRelayEventMessages(ctx, relayBatchSize)
	if err != nil {
		return err
	}

	var publish_err error
	for _, message := range messages {
		publish_err = r.publisher.Publish(ctx, message.EventType, message.Message)
		if errors.Is(publish_err, ErrNoQueueForMessage) {
			// the consumer has never been started: keep the message, try later and let the others go first
			r.logger.PrintError(publish_err.Error(), map[string]string{"routing_key": message.EventType})
			publish_err = nil
			if err = q.DelayRelayEventMessage(ctx, message.ID); err != nil {
				return err
			}
			continue
		}
		if publish_err != nil {
			break // RabbitMQ is down: the remaining messages stay in the table
		}
		if err = q.DeleteRelayEventMessage(ctx, message.ID); err != nil {
			return err
		}
	}

	// Commit even after a publish error, to remove the messages already published
	return errors.Join(publish_err, tx.Commit())
}
