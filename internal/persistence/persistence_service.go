package persistence

import (
	"context"
	"fmt"
	"time"

	pgx "github.com/jackc/pgx/v5"
	"github.com/mlilley/ha-logger/internal"
	"github.com/mlilley/ha-logger/internal/batcher"
	"github.com/mlilley/ha-logger/internal/clock"
	"github.com/mlilley/ha-logger/internal/config"
)

type entityValue struct {
	EntityId string
	T        time.Time
	V        any
}

type PersistenceService struct {
	cfg            *config.Config
	clk            clock.Clock
	cnn            *pgx.Conn
	valueChan      chan *entityValue
	stopChan       chan struct{}
	doneChan       chan struct{}
	createdSchemas map[string]bool
}

const c_BATCH_SIZE = 100
const c_FLUSH_INTERVAL_MSECS = 5000
const c_MAX_VALUE_CHAN_SIZE = 5000

func NewPersistenceService(cfg *config.Config, clk clock.Clock) *PersistenceService {
	return &PersistenceService{
		cfg:            cfg,
		clk:            clk,
		valueChan:      make(chan *entityValue, c_MAX_VALUE_CHAN_SIZE),
		stopChan:       make(chan struct{}),
		doneChan:       make(chan struct{}),
		createdSchemas: map[string]bool{},
	}
}

func (s *PersistenceService) Start(ctx context.Context) error {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		s.cfg.Persistence.Username,
		s.cfg.Persistence.Password,
		s.cfg.Persistence.Host,
		s.cfg.Persistence.Port,
		s.cfg.Persistence.DbName,
	)

	cnn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("error connecting to db: %w", err)
	}
	s.cnn = cnn

	go batcher.Batcher(
		ctx,
		s.clk,
		s.valueChan,
		c_BATCH_SIZE,
		c_FLUSH_INTERVAL_MSECS*time.Millisecond,
		func(batch []*entityValue) { s.flush(batch) },
	)

	return nil
}

// Stop the service. Supports bounded graceful shutdown via ctx.
func (s *PersistenceService) Stop(ctx context.Context) error {
	close(s.stopChan)

	select {
	case <-s.doneChan:
	case <-ctx.Done():
		return ctx.Err()
	}

	return nil
}

// Enqueues some data for persisting to the db.
func (s *PersistenceService) Write(entity *internal.Entity, t time.Time, v any) {
	s.valueChan <- &entityValue{EntityId: entity.Id, T: t, V: v}
}

// Batcher flush callback; write batch to the db.
func (s *PersistenceService) flush(batch []*entityValue) {
	ctx := context.TODO()

	// Partition batch by entity (ptr to slice avoids double hashing)
	entityValues := map[string]*[]*entityValue{}
	for _, v := range batch {
		values, ok := entityValues[v.EntityId]
		if !ok {
			entityValues[v.EntityId] = &[]*entityValue{v}
		} else {
			*values = append(*values, v)
		}
	}

	// Create schema for each entitiy, if not already done.
	needed := []string{}
	for entityId := range entityValues {
		if _, ok := s.createdSchemas[entityId]; !ok {
			needed = append(needed, entityId)
		}
	}
	if len(needed) > 0 {
		if err := s.ensureSchemasFor(ctx, needed); err != nil {
			err = fmt.Errorf("failed to create schemas: %w", err)
			// TODO: shutdown
			return
		}
	}

	// Write data for each partition.
	for entityId, values := range entityValues {
		if err := s.writeValuesFor(ctx, entityId, *values); err != nil {
			err = fmt.Errorf("failed to write values for batch: %w", err)
			// TODO: shutdown
			return
		}
	}
}

// Ensure schemas exist for given entities.
func (s *PersistenceService) ensureSchemasFor(
	ctx context.Context,
	entityIds []string,
) error {
	for _, entityId := range entityIds {
		_, err := s.cnn.Exec(ctx, fmt.Sprintf(
			`CREATE TABLE IF NOT EXISTS %s (t TIMESTAMP PRIMARY KEY, v FLOAT);`,
			entityId,
		))
		if err != nil {
			return err
		}
		s.createdSchemas[entityId] = true
	}
	return nil
}

// Write batch to db.
func (s *PersistenceService) writeValuesFor(
	ctx context.Context,
	entityId string,
	values []*entityValue,
) error {
	data := make([][]interface{}, len(values))
	for i, v := range values {
		data[i] = []interface{}{v.T, v.V}
	}

	// Pg Copy API (much faster than inserts).
	_, err := s.cnn.CopyFrom(
		ctx,
		pgx.Identifier{entityId},
		[]string{"t", "v"},
		pgx.CopyFromRows(data),
	)
	if err != nil {
		return err
	}

	return nil
}
