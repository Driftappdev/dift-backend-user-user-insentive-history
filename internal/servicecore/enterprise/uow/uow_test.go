package uow

import (
	"context"
	"errors"
	"testing"
)

type txStub struct {
	ctx        context.Context
	committed  bool
	rolledBack bool
}

func (t *txStub) Commit(context.Context) error { t.committed = true; return nil }
func (t *txStub) Rollback(context.Context) error {
	t.rolledBack = true
	return nil
}
func (t *txStub) Context() context.Context { return t.ctx }

type adapterStub struct {
	tx *txStub
}

func (a *adapterStub) Begin(ctx context.Context) (Tx, error) {
	a.tx = &txStub{ctx: ctx}
	return a.tx, nil
}

type repoStub struct{ name string }

func (r *repoStub) Name() string                         { return r.name }
func (r *repoStub) Save(context.Context, any) error      { return nil }
func (r *repoStub) Delete(context.Context, string) error { return nil }

func TestFactoryExecuteCommitsTransaction(t *testing.T) {
	t.Parallel()

	adapter := &adapterStub{}
	factory := NewFactory(FactoryConfig{TxAdapter: adapter})
	factory.Register(&repoStub{name: "users"})

	err := factory.Execute(context.Background(), "u-1", func(ctx context.Context, u *UnitOfWork) error {
		u.TrackInsert("user", "1", map[string]string{"name": "alice"})
		return nil
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if adapter.tx == nil || !adapter.tx.committed {
		t.Fatal("expected transaction to be committed")
	}
}

func TestFactoryExecuteRollsBackOnError(t *testing.T) {
	t.Parallel()

	adapter := &adapterStub{}
	factory := NewFactory(FactoryConfig{TxAdapter: adapter})

	err := factory.Execute(context.Background(), "u-1", func(context.Context, *UnitOfWork) error {
		return errors.New("boom")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if adapter.tx == nil || !adapter.tx.rolledBack {
		t.Fatal("expected transaction to be rolled back")
	}
}
