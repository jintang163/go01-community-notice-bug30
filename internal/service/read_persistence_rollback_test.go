package service

import (
	"context"
	"errors"
	"testing"
)

func TestFailedReadPersistenceDoesNotLeaveResidentMarkedRead(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	notice := env.createPublishedNotice(t, "持久化失败后的阅读状态")
	persistErr := errors.New("read persistence unavailable after memory commit")
	env.store.SetPersistHook(func() error { return persistErr })

	if err := env.svc.Read.MarkRead(ctx, env.resident.ID, notice.ID); !errors.Is(err, persistErr) {
		t.Fatalf("mark read error = %v, want %v", err, persistErr)
	}

	read, err := env.svc.Read.IsRead(ctx, env.resident.ID, notice.ID)
	if err != nil {
		t.Fatalf("query read state after failed operation: %v", err)
	}
	if read {
		t.Fatal("failed persistence left a visible read record in the running service")
	}
}
