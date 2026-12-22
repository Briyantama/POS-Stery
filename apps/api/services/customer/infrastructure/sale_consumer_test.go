package infrastructure_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Briyantama/POS-Stery/services/customer/infrastructure"
	"github.com/Briyantama/stery-kit/go/events"
	"uuid"
)

type fakeAwarder struct {
	calls  int
	points int
	err    error
}

func (f *fakeAwarder) Award(_ context.Context, _ string, _, _, _, _ uuid.UUID, points int) (bool, error) {
	f.calls++
	f.points = points
	return f.err == nil, f.err
}

func envelope(t *testing.T, customerID string, total float64) events.Envelope {
	t.Helper()
	p, _ := json.Marshal(map[string]any{"sale_id": uuid.NewV7().String(), "customer_id": customerID, "total": total})
	return events.Envelope{EventID: uuid.NewV7().String(), TenantID: uuid.NewV7().String(), Payload: p}
}

func TestLoyaltyHandler(t *testing.T) {
	cust := uuid.NewV7().String()
	for _, tc := range []struct {
		name      string
		env       events.Envelope
		awardErr  error
		wantCalls int
		wantPts   int
		wantErr   bool
	}{
		{"25,000 -> 2 points", envelope(t, cust, 25000), nil, 1, 2, false},
		{"no customer: ignored", envelope(t, "", 90000), nil, 0, 0, false},
		{"below one point: ignored", envelope(t, cust, 9999), nil, 0, 0, false},
		{"bad payload: dropped, not retried", events.Envelope{Payload: []byte(`nope`)}, nil, 0, 0, false},
		{"db error: returned so the entry stays pending", envelope(t, cust, 20000), errors.New("db down"), 1, 2, true},
	} {
		f := &fakeAwarder{err: tc.awardErr}
		err := infrastructure.LoyaltyHandler(f)(context.Background(), tc.env)
		if (err != nil) != tc.wantErr || f.calls != tc.wantCalls || f.points != tc.wantPts {
			t.Errorf("%s: err=%v calls=%d points=%d, want err=%v calls=%d points=%d", tc.name, err, f.calls, f.points, tc.wantErr, tc.wantCalls, tc.wantPts)
		}
	}
}
