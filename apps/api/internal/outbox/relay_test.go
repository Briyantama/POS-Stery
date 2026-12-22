package outbox_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"

	"github.com/Briyantama/POS-Stery/internal/outbox"
	"github.com/Briyantama/POS-Stery/internal/testdb"
	"github.com/Briyantama/stery-kit/go/events"
)

type fakePub struct {
	failOn int // 1-based call that fails; 0 = never
	got    []string
	calls  int
}

func (f *fakePub) Publish(_ context.Context, env events.Envelope) error {
	f.calls++
	if f.calls == f.failOn {
		return errors.New("stream down")
	}
	f.got = append(f.got, env.EventID)
	return nil
}

// A failed publish leaves the failing row and later rows unpublished; the next tick sends them in order,
// across tenants, and nothing is sent twice.
func TestRelayOnce_ResumesAfterFailureInOrder(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.NewMigratedURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	var ids []string
	for i := 0; i < 3; i++ {
		id, tenant := uuid.NewV7(), uuid.NewV7() // a different tenant per row
		ids = append(ids, id.String())
		env := `{"event_id":"` + id.String() + `","event_type":"Sale.Completed","tenant_id":"` + tenant.String() + `"}`
		if _, err := pool.Exec(ctx, `INSERT INTO sales.outbox (id, tenant_id, event_type, payload) VALUES ($1,$2,'Sale.Completed',$3)`, id, tenant, env); err != nil {
			t.Fatal(err)
		}
	}

	pub := &fakePub{failOn: 2}
	r := outbox.New(pool, pub, "sales.outbox")
	n, err := r.RelayOnce(ctx)
	if n != 1 || err == nil {
		t.Fatalf("first tick: n=%d err=%v, want 1 and an error", n, err)
	}
	n, err = r.RelayOnce(ctx)
	if n != 2 || err != nil {
		t.Fatalf("second tick: n=%d err=%v, want 2 and nil", n, err)
	}
	if n, _ = r.RelayOnce(ctx); n != 0 {
		t.Fatalf("third tick relayed %d, want 0", n)
	}
	if len(pub.got) != 3 || pub.got[0] != ids[0] || pub.got[1] != ids[1] || pub.got[2] != ids[2] {
		t.Errorf("published %v, want %v in order", pub.got, ids)
	}
}
