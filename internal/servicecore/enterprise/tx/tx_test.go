package tx

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestIsRetryable(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "deadlock sentinel", err: ErrDeadlock, want: true},
		{name: "serialization sentinel", err: ErrSerializationFail, want: true},
		{name: "postgres code", err: errors.New("pq: 40P01 deadlock detected"), want: true},
		{name: "normal error", err: errors.New("validation failed"), want: false},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := IsRetryable(tc.err); got != tc.want {
				t.Fatalf("IsRetryable(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

type participantStub struct {
	prepareErr error
	commitErr  error
	rolledBack bool
}

func (p *participantStub) Prepare(context.Context, string) error { return p.prepareErr }
func (p *participantStub) Commit(context.Context, string) error  { return p.commitErr }
func (p *participantStub) Rollback(context.Context, string) error {
	p.rolledBack = true
	return nil
}

func TestTwoPCCoordinatorPrepareRollback(t *testing.T) {
	t.Parallel()

	first := &participantStub{}
	second := &participantStub{prepareErr: errors.New("prepare failed")}
	coordinator := NewTwoPCCoordinator(first, second)

	err := coordinator.Execute(context.Background(), "tx-1")
	if err == nil {
		t.Fatal("expected prepare failure")
	}
	if !first.rolledBack {
		t.Fatal("expected prepared participant to be rolled back")
	}
}

func TestHandleTimeout(t *testing.T) {
	t.Parallel()

	deadline := time.Now().Add(-time.Second)
	handle := &Handle{state: TxActive, deadline: &deadline}
	if err := handle.checkTimeout(); !errors.Is(err, ErrTxTimeout) {
		t.Fatalf("checkTimeout() error = %v, want %v", err, ErrTxTimeout)
	}
}
