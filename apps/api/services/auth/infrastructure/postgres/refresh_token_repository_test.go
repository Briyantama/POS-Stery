package postgres_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"

	"github.com/Briyantama/POS-Stery/internal/testdb"
	"github.com/Briyantama/POS-Stery/services/auth/domain"
	"github.com/Briyantama/POS-Stery/services/auth/infrastructure/postgres"
)

func newToken(tenantID, userID, familyID uuid.UUID) *domain.RefreshToken {
	id := uuid.NewV7()
	return &domain.RefreshToken{
		ID: id, UserID: userID, TenantID: tenantID, FamilyID: familyID,
		TokenHash: "hash-" + id.String(), ExpiresAt: time.Now().Add(time.Hour),
	}
}

// Two concurrent Rotate calls on the same refresh token: exactly one wins, the loser gets
// ErrUnauthenticated and leaves no new token behind. Runs as pos_app against real Postgres.
func TestRotate_ConcurrentExactlyOneWins(t *testing.T) {
	ctx := context.Background()
	dbURL := testdb.NewMigratedURL(t)
	admin, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	app, err := pgxpool.New(ctx, testdb.AsApp(t, dbURL))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)

	tenantID, userID := uuid.NewV7(), uuid.NewV7()
	if _, err := admin.Exec(ctx, `INSERT INTO auth.tenants (id, name, slug) VALUES ($1, 't', 't')`, tenantID); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO auth.users (id, tenant_id, email, password_hash, name) VALUES ($1, $2, 'u@t.test', 'x', 'u')`, userID, tenantID); err != nil {
		t.Fatal(err)
	}
	repo := postgres.NewRefreshTokenRepository(app)

	for round := range 10 {
		old := newToken(tenantID, userID, uuid.NewV7())
		if err := repo.Create(ctx, old); err != nil {
			t.Fatal(err)
		}
		next := [2]*domain.RefreshToken{newToken(tenantID, userID, old.FamilyID), newToken(tenantID, userID, old.FamilyID)}

		var wg sync.WaitGroup
		var errs [2]error
		start := make(chan struct{})
		for i := range next {
			wg.Go(func() {
				<-start
				errs[i] = repo.Rotate(ctx, old.ID, next[i])
			})
		}
		close(start)
		wg.Wait()

		winner := -1
		for i, e := range errs {
			switch {
			case e == nil && winner == -1:
				winner = i
			case e == nil:
				t.Fatalf("round %d: both rotations succeeded", round)
			case !errors.Is(e, domain.ErrUnauthenticated):
				t.Fatalf("round %d: loser error = %v, want ErrUnauthenticated", round, e)
			}
		}
		if winner == -1 {
			t.Fatalf("round %d: no rotation succeeded: %v", round, errs)
		}

		var replacedBy uuid.UUID
		var n int
		if err := admin.QueryRow(ctx, `SELECT replaced_by FROM auth.refresh_tokens WHERE id = $1`, old.ID).Scan(&replacedBy); err != nil {
			t.Fatal(err)
		}
		if err := admin.QueryRow(ctx, `SELECT count(*) FROM auth.refresh_tokens WHERE id IN ($1, $2)`, next[0].ID, next[1].ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if replacedBy != next[winner].ID || n != 1 {
			t.Fatalf("round %d: replaced_by = %s (want %s), surviving new tokens = %d (want 1)", round, replacedBy, next[winner].ID, n)
		}
	}
}
