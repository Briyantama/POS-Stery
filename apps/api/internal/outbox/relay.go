// Package outbox relays committed outbox rows to the Dragonfly event stream (ADR-0003).
package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/Briyantama/stery-kit/go/events"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	batchSize     = 100
	retention     = 7 * 24 * time.Hour
	purgeInterval = time.Hour
	// anyTenant fills app.tenant_id so policies that cast it never see an empty string on a reused connection.
	anyTenant = "00000000-0000-0000-0000-000000000000"
)

// Publisher is the part of events.Publisher the relay needs.
type Publisher interface {
	Publish(ctx context.Context, env events.Envelope) error
}

// Relay moves rows of one outbox table to the stream, at least once and per-batch ordered.
type Relay struct {
	pool  *pgxpool.Pool
	pub   Publisher
	table string // schema-qualified, a constant of the caller, never user input
}

// New returns a Relay for table (for example "sales.outbox").
func New(pool *pgxpool.Pool, pub Publisher, table string) *Relay {
	return &Relay{pool: pool, pub: pub, table: table}
}

// Run relays every interval until ctx ends. Safe with several instances: rows are claimed with SKIP LOCKED.
func (r *Relay) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	var lastPurge time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if _, err := r.RelayOnce(ctx); err != nil {
			slog.ErrorContext(ctx, "outbox relay", "table", r.table, "error", err)
		}
		if time.Since(lastPurge) >= purgeInterval {
			lastPurge = time.Now()
			if err := r.purge(ctx); err != nil {
				slog.ErrorContext(ctx, "outbox purge", "table", r.table, "error", err)
			}
		}
	}
}

// RelayOnce publishes one batch and returns how many rows went out. A failed publish stops the batch
// and leaves that row (and later ones) for the next tick; rows already published stay marked.
func (r *Relay) RelayOnce(ctx context.Context) (int, error) {
	tx, err := r.begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `SELECT id, payload FROM `+r.table+
		` WHERE published_at IS NULL ORDER BY created_at, id LIMIT $1 FOR UPDATE SKIP LOCKED`, batchSize)
	if err != nil {
		return 0, fmt.Errorf("claim outbox rows: %w", err)
	}
	type row struct {
		id      string
		payload []byte
	}
	var batch []row
	for rows.Next() {
		var x row
		if err := rows.Scan(&x.id, &x.payload); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan outbox row: %w", err)
		}
		batch = append(batch, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("read outbox rows: %w", err)
	}

	var done []string
	var pubErr error
	for _, x := range batch {
		var env events.Envelope
		if err := json.Unmarshal(x.payload, &env); err != nil {
			pubErr = fmt.Errorf("outbox row %s: bad payload: %w", x.id, err)
			break
		}
		if err := r.pub.Publish(ctx, env); err != nil {
			pubErr = err
			break
		}
		done = append(done, x.id)
	}
	if len(done) > 0 {
		if _, err := tx.Exec(ctx, `UPDATE `+r.table+` SET published_at = now() WHERE id = ANY($1::uuid[])`, done); err != nil {
			return 0, fmt.Errorf("mark published: %w", err)
		}
		if err := tx.Commit(ctx); err != nil {
			return 0, fmt.Errorf("commit relay: %w", err)
		}
	}
	return len(done), pubErr
}

func (r *Relay) purge(ctx context.Context) error {
	tx, err := r.begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `DELETE FROM `+r.table+` WHERE published_at < $1`, time.Now().Add(-retention)); err != nil {
		return fmt.Errorf("purge outbox: %w", err)
	}
	return tx.Commit(ctx)
}

func (r *Relay) begin(ctx context.Context) (pgx.Tx, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin relay tx: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.relay', 'on', true), set_config('app.tenant_id', $1, true), set_config('app.store_id', '', true)`, anyTenant); err != nil {
		_ = tx.Rollback(ctx)
		return nil, fmt.Errorf("set relay context: %w", err)
	}
	return tx, nil
}
