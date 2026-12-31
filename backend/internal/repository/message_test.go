package repository

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"slices"
	"sync"
	"testing"

	"github.com/Natti3588/Ippo/backend/internal/database"
	"github.com/Natti3588/Ippo/backend/internal/database/sqlcgen"
	"github.com/Natti3588/Ippo/backend/internal/domain"
	"github.com/google/uuid"
)

func TestMessagesMySQL(t *testing.T) {
	raw := os.Getenv("IPPO_TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("set IPPO_TEST_DATABASE_URL to run against a migrated MySQL database")
	}
	dsn, err := database.AppDSN(raw)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ctx := t.Context()
	repo := NewMessageRepository(db)

	createUser := func(t *testing.T, name string) string {
		t.Helper()
		id := uuid.New()
		if err := repo.q.CreateUser(ctx, sqlcgen.CreateUserParams{
			ID: id[:], DisplayName: name, Email: id.String() + "@example.invalid", PasswordHash: "unused",
		}); err != nil {
			t.Fatal(err)
		}
		// t.Context() は後片付けの前に取り消されるので使わない。
		t.Cleanup(func() {
			if _, err := db.ExecContext(context.Background(), "DELETE FROM users WHERE id = ?", id[:]); err != nil {
				t.Errorf("delete user: %v", err)
			}
		})
		return id.String()
	}
	messageIDs := func(t *testing.T, viewer, partner string) []string {
		t.Helper()
		messages, err := repo.ListMessages(ctx, viewer, partner, "", "", 10)
		if err != nil {
			t.Fatalf("list messages: %v", err)
		}
		ids := make([]string, 0, len(messages))
		for _, m := range messages {
			ids = append(ids, m.Id)
		}
		return ids
	}
	// sendAtOnce は2つの送信を同じ合図で始め、それぞれのエラーを返す。
	sendAtOnce := func(pairs [2][2]string) [2]error {
		var errs [2]error
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i, p := range pairs {
			wg.Go(func() {
				<-start
				_, errs[i] = repo.SendMessage(ctx, p[0], p[1], "test")
			})
		}
		close(start)
		wg.Wait()
		return errs
	}

	t.Run("同時に送った2通目", func(t *testing.T) {
		for range 20 {
			x, y := createUser(t, "X"), createUser(t, "Y")
			errs := sendAtOnce([2][2]string{{x, y}, {x, y}})
			if errs[0] != nil {
				errs[0], errs[1] = errs[1], errs[0]
			}
			if errs[0] != nil {
				t.Fatalf("both failed: %v, %v", errs[0], errs[1])
			}
			var restricted *domain.SendRestrictedError
			if !errors.As(errs[1], &restricted) || restricted.Restriction != domain.SendAwaitingReply {
				t.Fatalf("second send: err=%v, want %q", errs[1], domain.SendAwaitingReply)
			}
			if ids := messageIDs(t, x, y); len(ids) != 1 {
				t.Fatalf("messages: %d", len(ids))
			}
		}
	})

	t.Run("同時に送り合った最初の1通", func(t *testing.T) {
		for range 20 {
			x, y := createUser(t, "X"), createUser(t, "Y")
			if errs := sendAtOnce([2][2]string{{x, y}, {y, x}}); errs[0] != nil || errs[1] != nil {
				t.Fatalf("send: %v, %v", errs[0], errs[1])
			}
			if items, err := repo.ListConversations(ctx, x, 100); err != nil || len(items) != 1 {
				t.Fatalf("conversations: %+v err=%v", items, err)
			}
			if ids := messageIDs(t, x, y); len(ids) != 2 {
				t.Fatalf("messages: %d", len(ids))
			}
		}
	})

	t.Run("他人の会話は読めない", func(t *testing.T) {
		x, y, other := createUser(t, "X"), createUser(t, "Y"), createUser(t, "Other")
		secret, err := repo.SendMessage(ctx, x, y, "secret")
		if err != nil {
			t.Fatal(err)
		}
		own, err := repo.SendMessage(ctx, other, y, "test")
		if err != nil {
			t.Fatal(err)
		}

		if ids := messageIDs(t, other, y); !slices.Equal(ids, []string{own.Id}) {
			t.Fatalf("messages: %v, want only %s", ids, own.Id)
		}
		if err := repo.MarkRead(ctx, other, y, secret.Id); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("mark read: err=%v, want ErrNotFound", err)
		}
	})
}
