package service

import (
	"context"
	"errors"
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Natti3588/Ippo/backend/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

const (
	correctPassword = "correct-password"
	wrongPassword   = "wrong-password"
)

var (
	ipA = netip.MustParsePrefix("192.0.2.1/32")
	ipB = netip.MustParsePrefix("192.0.2.2/32")
)

type fakeAuthRepo struct {
	AuthRepository
	hash    string
	findErr error
}

func (f *fakeAuthRepo) FindUserByEmail(_ context.Context, email string) (domain.User, error) {
	if f.findErr != nil {
		return domain.User{}, f.findErr
	}
	if email != "a@example.com" && email != "b@example.com" {
		return domain.User{}, domain.ErrNotFound
	}
	return domain.User{Id: email, Email: email, PasswordHash: f.hash}, nil
}

func (f *fakeAuthRepo) CreateSession(context.Context, string, string, time.Time) error {
	return nil
}

type loginEnv struct {
	t    *testing.T
	now  time.Time
	repo *fakeAuthRepo
	svc  *AuthService
}

func newLoginEnv(t *testing.T) *loginEnv {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(correctPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	env := &loginEnv{
		t:    t,
		now:  time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC),
		repo: &fakeAuthRepo{hash: string(hash)},
	}
	env.svc = NewAuthService(env.repo, NewLoginLimiter(func() time.Time { return env.now }))
	return env
}

func (e *loginEnv) login(ip netip.Prefix, email, password string) error {
	_, _, err := e.svc.Login(context.Background(), email, password, ip)
	return err
}

func (e *loginEnv) fail(ip netip.Prefix, email string, times int) {
	e.t.Helper()
	for i := range times {
		if err := e.login(ip, email, wrongPassword); !errors.Is(err, domain.ErrInvalidCredentials) {
			e.t.Fatalf("%s の失敗 %d 回目: err = %v, want ErrInvalidCredentials", email, i+1, err)
		}
	}
}

func (e *loginEnv) wantBlocked(ip netip.Prefix, email string, retryAfter time.Duration) {
	e.t.Helper()
	err := e.login(ip, email, correctPassword)
	tooMany, ok := errors.AsType[*domain.TooManyAttemptsError](err)
	if !ok {
		e.t.Fatalf("err = %v, want TooManyAttemptsError", err)
	}
	if tooMany.RetryAfter != retryAfter {
		e.t.Errorf("RetryAfter = %v, want %v", tooMany.RetryAfter, retryAfter)
	}
}

func TestLoginBlocksAfterTenFailures(t *testing.T) {
	env := newLoginEnv(t)

	env.fail(ipA, "a@example.com", 10)
	env.wantBlocked(ipA, "a@example.com", 3*time.Minute)

	if err := env.login(ipB, "a@example.com", correctPassword); err != nil {
		t.Errorf("別の IP アドレスからのログイン: %v", err)
	}
}

func TestLoginWindowStartsAtFirstFailure(t *testing.T) {
	env := newLoginEnv(t)
	start := env.now

	env.fail(ipA, "a@example.com", 1)
	env.now = start.Add(time.Minute)
	env.fail(ipA, "a@example.com", 9)

	env.now = start.Add(2*time.Minute + 59*time.Second)
	env.wantBlocked(ipA, "a@example.com", time.Second)

	env.now = start.Add(3 * time.Minute)
	if err := env.login(ipA, "a@example.com", correctPassword); err != nil {
		t.Errorf("3分後のログイン: %v", err)
	}
}

func TestLoginSuccessClearsOnlyThatEmail(t *testing.T) {
	env := newLoginEnv(t)

	env.fail(ipA, "a@example.com", 3)
	env.fail(ipA, "A@example.com", 1)
	env.fail(ipA, "b@example.com", 5)
	if err := env.login(ipA, "a@example.com", correctPassword); err != nil {
		t.Fatalf("10回目のログイン: %v", err)
	}

	env.fail(ipA, "b@example.com", 5)
	env.wantBlocked(ipA, "b@example.com", 3*time.Minute)
}

func TestLoginRepositoryErrorIsNotCounted(t *testing.T) {
	env := newLoginEnv(t)

	env.repo.findErr = errors.New("db down")
	for range 10 {
		if err := env.login(ipA, "a@example.com", correctPassword); !errors.Is(err, env.repo.findErr) {
			t.Fatalf("err = %v, want %v", err, env.repo.findErr)
		}
	}

	env.repo.findErr = nil
	if err := env.login(ipA, "a@example.com", correctPassword); err != nil {
		t.Errorf("DB が戻ったあとのログイン: %v", err)
	}
}

func TestLoginLimiterConcurrentAttempts(t *testing.T) {
	limiter := NewLoginLimiter(time.Now)

	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if _, err := limiter.reserve(ipA, "a@example.com"); err == nil {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()

	if got := allowed.Load(); got != 10 {
		t.Errorf("通った数 = %d, want 10", got)
	}
}

func TestLoginLimiterIgnoresExpiredAttempt(t *testing.T) {
	now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	limiter := NewLoginLimiter(func() time.Time { return now })

	old, err := limiter.reserve(ipA, "a@example.com")
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(3 * time.Minute)
	for i := range 10 {
		if _, err := limiter.reserve(ipA, "a@example.com"); err != nil {
			t.Fatalf("新しい期間の %d 回目: %v", i+1, err)
		}
	}

	old.cancel()
	if _, err := limiter.reserve(ipA, "a@example.com"); err == nil {
		t.Error("前の期間の取り消しで、新しい期間の回数が減った")
	}
}
