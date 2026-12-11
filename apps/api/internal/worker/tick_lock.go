package worker

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// workerLockKey is the Postgres advisory lock the ticking worker holds. A
// deploy runs the new container beside the old one until the old one stops,
// and two workers would run the same checks and send their alerts twice
// (ADR workers). Any fixed number works; this one spells "chkmeup1".
const workerLockKey int64 = 0x63686b6d65757031

// tickLock is a session-level advisory lock held on one connection of its
// own, so it lasts until the process exits or that connection drops. A nil
// pool always holds it: tests that run the worker alone.
type tickLock struct {
	pool   *pgxpool.Pool
	key    int64
	conn   *pgxpool.Conn
	locked bool
}

// held reports whether this worker holds the lock, taking it when it's free,
// and the error that kept it from finding out. A connection error drops the
// connection, and with it the lock, so the next call tries afresh.
func (l *tickLock) held(ctx context.Context) (bool, error) {
	if l.pool == nil {
		return true, nil
	}
	if l.conn == nil {
		conn, err := l.pool.Acquire(ctx)
		if err != nil {
			return false, fmt.Errorf("acquire tick lock connection: %w", err)
		}
		l.conn = conn
	}
	if l.locked {
		// Taking it again would stack another hold on the session each tick;
		// a live connection still holds the one it has.
		if err := l.conn.Ping(ctx); err != nil {
			l.release()
			return false, fmt.Errorf("ping tick lock connection: %w", err)
		}
		return true, nil
	}
	if err := l.conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", l.key).Scan(&l.locked); err != nil {
		l.release()
		return false, fmt.Errorf("take tick lock: %w", err)
	}
	return l.locked, nil
}

// release lets the lock go before handing the connection back to the pool:
// closing it alone frees the lock only once the server notices, so the next
// worker could still find it taken. A connection that can't unlock is closed.
func (l *tickLock) release() {
	if l.conn == nil {
		return
	}
	if _, err := l.conn.Exec(context.Background(), "SELECT pg_advisory_unlock_all()"); err != nil {
		_ = l.conn.Conn().Close(context.Background())
	}
	l.conn.Release()
	l.conn, l.locked = nil, false
}
