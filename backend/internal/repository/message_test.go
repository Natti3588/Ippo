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
	learners := NewLearnerRepository(db)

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
	send := func(t *testing.T, from, to string) domain.Message {
		t.Helper()
		m, err := repo.SendMessage(ctx, from, to, "test 😀")
		if err != nil {
			t.Fatalf("send: %v", err)
		}
		if _, err := uuid.Parse(m.Id); err != nil || m.SenderID != from || m.Body != "test 😀" || m.SentAt.IsZero() {
			t.Fatalf("sent message: %+v", m)
		}
		return m
	}
	checkRestricted := func(t *testing.T, err error, want domain.SendRestriction) {
		t.Helper()
		var restricted *domain.SendRestrictedError
		if !errors.As(err, &restricted) || restricted.Restriction != want {
			t.Fatalf("send: err=%v, want %q", err, want)
		}
	}
	checkState := func(t *testing.T, viewer, partner, name string, want domain.SendRestriction) {
		t.Helper()
		state, err := repo.ConversationState(ctx, viewer, partner)
		if err != nil || state.Restriction != want || state.Partner != (domain.ConversationPartner{Id: partner, DisplayName: name}) {
			t.Fatalf("state: %+v err=%v, want %q", state, err, want)
		}
	}
	messageIDs := func(t *testing.T, viewer, partner, before, after string, limit int32) []string {
		t.Helper()
		messages, err := repo.ListMessages(ctx, viewer, partner, before, after, limit)
		if err != nil {
			t.Fatalf("list messages: %v", err)
		}
		ids := make([]string, 0, len(messages))
		for _, m := range messages {
			ids = append(ids, m.Id)
		}
		return ids
	}
	conversations := func(t *testing.T, user string) []domain.ConversationSummary {
		t.Helper()
		items, err := repo.ListConversations(ctx, user, 100)
		if err != nil {
			t.Fatalf("list conversations: %v", err)
		}
		return items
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

	a, b := createUser(t, "A"), createUser(t, "B")

	t.Run("最初の1通で会話ができる", func(t *testing.T) {
		send(t, a, b)
		mine, theirs := conversations(t, a), conversations(t, b)
		if len(mine) != 1 || mine[0].Partner.Id != b || mine[0].HasUnread {
			t.Fatalf("sender: %+v", mine)
		}
		if len(theirs) != 1 || theirs[0].Partner.Id != a || theirs[0].Partner.DisplayName != "A" || !theirs[0].HasUnread ||
			theirs[0].LastMessagePreview != "test 😀" || theirs[0].Truncated {
			t.Fatalf("recipient: %+v", theirs)
		}
	})

	t.Run("返事待ちの2通目", func(t *testing.T) {
		_, err := repo.SendMessage(ctx, a, b, "second")
		checkRestricted(t, err, domain.SendAwaitingReply)
		checkState(t, a, b, "B", domain.SendAwaitingReply)
		if ids := messageIDs(t, a, b, "", "", 10); len(ids) != 1 {
			t.Fatalf("messages: %d", len(ids))
		}
	})

	t.Run("返事が来たら送れる", func(t *testing.T) {
		send(t, b, a)
		send(t, a, b)
	})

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
			checkRestricted(t, errs[1], domain.SendAwaitingReply)
			if ids := messageIDs(t, x, y, "", "", 10); len(ids) != 1 {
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
			if items := conversations(t, x); len(items) != 1 {
				t.Fatalf("conversations: %+v", items)
			}
			if ids := messageIDs(t, x, y, "", "", 10); len(ids) != 2 {
				t.Fatalf("messages: %d", len(ids))
			}
		}
	})

	t.Run("いない相手", func(t *testing.T) {
		before := len(conversations(t, a))
		if _, err := repo.SendMessage(ctx, a, uuid.NewString(), "test"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("send: %v", err)
		}
		if after := len(conversations(t, a)); after != before {
			t.Fatalf("conversations: %d, want %d", after, before)
		}
	})

	t.Run("ブロックすると送れない", func(t *testing.T) {
		if err := repo.Block(ctx, a, b); err != nil {
			t.Fatal(err)
		}
		_, err := repo.SendMessage(ctx, a, b, "test")
		checkRestricted(t, err, domain.SendBlocking)
		_, err = repo.SendMessage(ctx, b, a, "test")
		checkRestricted(t, err, domain.SendUnavailable)
		checkState(t, a, b, "B", domain.SendBlocking)
		checkState(t, b, a, "A", domain.SendUnavailable)
	})

	t.Run("ブロックを解くと送れる", func(t *testing.T) {
		if err := repo.Unblock(ctx, a, b); err != nil {
			t.Fatal(err)
		}
		if err := repo.Unblock(ctx, a, b); err != nil {
			t.Fatalf("unblock again: %v", err)
		}
		send(t, a, b)
	})

	t.Run("2回ブロックしても1回と同じ", func(t *testing.T) {
		for range 2 {
			if err := repo.Block(ctx, a, b); err != nil {
				t.Fatal(err)
			}
		}
		blocked, err := repo.ListBlocked(ctx, a, 100)
		if err != nil || !slices.Equal(blocked, []domain.BlockedLearner{{Id: b, DisplayName: "B"}}) {
			t.Fatalf("blocked: %+v err=%v", blocked, err)
		}
	})

	t.Run("いない学習者はブロックできない", func(t *testing.T) {
		if err := repo.Block(ctx, a, uuid.NewString()); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("block: %v", err)
		}
	})

	t.Run("プロフィールのブロック", func(t *testing.T) {
		if err := repo.Block(ctx, a, b); err != nil {
			t.Fatal(err)
		}
		if p, err := learners.FindLearner(ctx, b, a); err != nil || !p.Blocking {
			t.Fatalf("blocker's view: %+v err=%v", p, err)
		}
		if p, err := learners.FindLearner(ctx, a, b); err != nil || p.Blocking {
			t.Fatalf("blocked learner's view: %+v err=%v", p, err)
		}
	})

	e, f, g, h := createUser(t, "E"), createUser(t, "F"), createUser(t, "G"), createUser(t, "H")
	m1, m2, m3 := send(t, e, f), send(t, f, e), send(t, e, f)
	checkUnread := func(t *testing.T, user string, want bool) {
		t.Helper()
		var count int64
		if want {
			count = 1
		}
		items := conversations(t, user)
		if len(items) != 1 || items[0].HasUnread != want {
			t.Fatalf("conversations: %+v, want unread=%v", items, want)
		}
		if n, err := repo.CountUnreadConversations(ctx, user); err != nil || n != count {
			t.Fatalf("unread count: %d err=%v, want %d", n, err, count)
		}
	}

	t.Run("未読と読んだところ", func(t *testing.T) {
		checkUnread(t, f, true)
		for _, m := range []domain.Message{m3, m1} {
			if err := repo.MarkRead(ctx, f, e, m.Id); err != nil {
				t.Fatal(err)
			}
			checkUnread(t, f, false)
		}
	})
	m4 := send(t, e, f)
	t.Run("新しく届くとまた未読になる", func(t *testing.T) {
		checkUnread(t, f, true)
	})

	t.Run("読んだところは会話のメッセージだけ", func(t *testing.T) {
		other := send(t, h, f)
		for _, id := range []string{other.Id, uuid.NewString()} {
			if err := repo.MarkRead(ctx, f, e, id); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("mark read: %v", err)
			}
		}
	})

	t.Run("一覧の並び", func(t *testing.T) {
		send(t, e, g)
		items := conversations(t, e)
		if len(items) != 2 || items[0].Partner.Id != g || items[1].Partner.Id != f {
			t.Fatalf("conversations: %+v", items)
		}
	})

	t.Run("会話の一覧の上限", func(t *testing.T) {
		items, err := repo.ListConversations(ctx, e, 1)
		if err != nil || len(items) != 1 || items[0].Partner.Id != g {
			t.Fatalf("conversations: %+v err=%v", items, err)
		}
	})

	t.Run("ブロックの一覧の上限", func(t *testing.T) {
		for _, id := range []string{f, g} {
			if err := repo.Block(ctx, h, id); err != nil {
				t.Fatal(err)
			}
		}
		if blocked, err := repo.ListBlocked(ctx, h, 1); err != nil || len(blocked) != 1 {
			t.Fatalf("blocked: %+v err=%v", blocked, err)
		}
	})

	t.Run("メッセージの読み方", func(t *testing.T) {
		tests := []struct {
			name          string
			before, after string
			want          []string
		}{
			{"最新", "", "", []string{m4.Id, m3.Id}},
			{"m3 より前", m3.Id, "", []string{m2.Id, m1.Id}},
			{"m2 より後", "", m2.Id, []string{m3.Id, m4.Id}},
		}
		for _, tt := range tests {
			if got := messageIDs(t, e, f, tt.before, tt.after, 2); !slices.Equal(got, tt.want) {
				t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
			}
		}
	})

	t.Run("会話のない相手", func(t *testing.T) {
		messages, err := repo.ListMessages(ctx, e, h, "", "", 10)
		if err != nil || messages == nil || len(messages) != 0 {
			t.Fatalf("messages: %+v err=%v", messages, err)
		}
		checkState(t, e, h, "H", domain.SendAllowed)

		missing := uuid.NewString()
		if _, err := repo.ListMessages(ctx, e, missing, "", "", 10); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("messages with missing learner: %v", err)
		}
		if _, err := repo.ConversationState(ctx, e, missing); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("state with missing learner: %v", err)
		}
	})

	t.Run("他人の会話は読めない", func(t *testing.T) {
		got := messageIDs(t, g, e, "", "", 10)
		for _, m := range []domain.Message{m1, m2, m3, m4} {
			if slices.Contains(got, m.Id) {
				t.Fatalf("read %s of another conversation", m.Id)
			}
		}
		if err := repo.MarkRead(ctx, g, e, m1.Id); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("mark read: %v", err)
		}
	})
}
