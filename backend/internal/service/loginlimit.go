package service

import (
	"crypto/sha256"
	"net/netip"
	"sync"
	"time"

	"github.com/Natti3588/Ippo/backend/internal/domain"
)

// 同じ IP アドレスからのログイン失敗は、loginWindow の間に maxLoginFailures 回まで許容する。
const (
	maxLoginFailures = 10
	loginWindow      = 3 * time.Minute
)

// loginSweepInterval は、期限の切れた記録を消す間隔。
const loginSweepInterval = time.Minute

// LoginLimiter は、ログイン失敗の回数を IP アドレスごとに数える。
// 回数はメモリに置くので、サーバーを2台以上にすると台ごとに数える。
type LoginLimiter struct {
	now func() time.Time

	mu       sync.Mutex
	failures map[netip.Prefix]*loginFailures
	sweptAt  time.Time
}

// loginFailures は、1つの IP アドレスの1期間分の失敗。
// byEmail のキーは、長いメールアドレスを送られても大きさが変わらないようにハッシュにする。
type loginFailures struct {
	resetAt time.Time
	total   int
	byEmail map[[sha256.Size]byte]int
}

// loginAttempt は、先に数えておいたログイン1回分。
type loginAttempt struct {
	limiter  *LoginLimiter
	failures *loginFailures
	email    [sha256.Size]byte
}

func NewLoginLimiter(now func() time.Time) *LoginLimiter {
	return &LoginLimiter{
		now:      now,
		failures: make(map[netip.Prefix]*loginFailures),
		sweptAt:  now(),
	}
}

// reserve は失敗を1回分、先に数える。上限に達していれば TooManyAttemptsError を返す。
// パスワードの照合のあとに数えると、同時に送られた試行が上限をすり抜ける。
func (l *LoginLimiter) reserve(ip netip.Prefix, email string) (*loginAttempt, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	f := l.failures[ip]
	if f == nil || !now.Before(f.resetAt) {
		f = &loginFailures{
			resetAt: now.Add(loginWindow),
			byEmail: make(map[[sha256.Size]byte]int),
		}
		l.failures[ip] = f
	}
	if f.total >= maxLoginFailures {
		return nil, &domain.TooManyAttemptsError{RetryAfter: f.resetAt.Sub(now)}
	}

	a := &loginAttempt{limiter: l, failures: f, email: sha256.Sum256([]byte(email))}
	f.total++
	f.byEmail[a.email]++
	return a, nil
}

// sweep は期限の切れた記録を消す。l.mu を取ってから呼ぶ。
func (l *LoginLimiter) sweep(now time.Time) {
	if now.Sub(l.sweptAt) < loginSweepInterval {
		return
	}
	l.sweptAt = now
	for ip, f := range l.failures {
		if !now.Before(f.resetAt) {
			delete(l.failures, ip)
		}
	}
}

// cancel はこの1回分を取り消す。
func (a *loginAttempt) cancel() {
	a.limiter.mu.Lock()
	defer a.limiter.mu.Unlock()

	// 同時に進んだ別のログインが成功していれば、この1回分はもう消えている。
	if a.failures.byEmail[a.email] == 0 {
		return
	}
	a.failures.total--
	a.failures.byEmail[a.email]--
}

// succeed は、この IP アドレスからの失敗のうち、ログインできたメールアドレスの分を消す。
// 全部を消すと、自分のアカウントでログインするだけで、他人のパスワードを試した回数まで消せてしまう。
func (a *loginAttempt) succeed() {
	a.limiter.mu.Lock()
	defer a.limiter.mu.Unlock()

	a.failures.total -= a.failures.byEmail[a.email]
	delete(a.failures.byEmail, a.email)
}
