package command

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/mattn/go-sqlite3"
)

var ErrScrobbleQueueUnavailable = errors.New("playback retry queue unavailable")

// ScrobbleRecorder writes immediately unless SQLite is locked. One worker
// retries pending plays independently of the requests that submitted them.
type ScrobbleRecorder struct {
	db      *sql.DB
	pending chan scrobble
	done    chan struct{}
	cancel  context.CancelFunc
	mu      sync.Mutex
	closed  bool
}

func NewScrobbleRecorder(db *sql.DB) *ScrobbleRecorder {
	ctx, cancel := context.WithCancel(context.Background())
	r := &ScrobbleRecorder{
		db:      db,
		pending: make(chan scrobble, 1024),
		done:    make(chan struct{}),
		cancel:  cancel,
	}
	go r.run(ctx)
	return r
}

func databaseLocked(err error) bool {
	var sqliteErr sqlite3.Error
	return errors.As(err, &sqliteErr) &&
		(sqliteErr.Code == sqlite3.ErrBusy || sqliteErr.Code == sqlite3.ErrLocked)
}

// Record reports whether the play was queued in memory for a later write.
func (r *ScrobbleRecorder) Record(ctx context.Context, input ScrobbleRequest) (queued bool, err error) {
	if input.ID <= 0 || input.Time <= 0 || input.Submission == nil {
		return false, ErrInvalidScrobble
	}
	play := scrobble{trackID: input.ID, playedAt: input.Time, completed: *input.Submission}
	if err := play.record(ctx, r.db); !databaseLocked(err) {
		return false, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return false, ErrScrobbleQueueUnavailable
	}
	select {
	case r.pending <- play:
		return true, nil
	default:
		return false, ErrScrobbleQueueUnavailable
	}
}

func (r *ScrobbleRecorder) run(ctx context.Context) {
	defer close(r.done)
	defer r.cancel()
	for play := range r.pending {
		err := r.retry(ctx, play)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			slog.Error("unable to record queued playback", "track_id", play.trackID,
				"played_at", play.playedAt, "error", err)
		}
	}
}

func (r *ScrobbleRecorder) retry(ctx context.Context, play scrobble) error {
	delay := 250 * time.Millisecond
	for {
		if err := play.record(ctx, r.db); !databaseLocked(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			delay = min(2*time.Second, 2*delay)
		}
	}
}

// Shutdown stops accepting retries and gives pending plays until the deadline
// to commit before the server closes its database.
func (r *ScrobbleRecorder) Shutdown(ctx context.Context) error {
	r.mu.Lock()
	if !r.closed {
		r.closed = true
		close(r.pending)
	}
	r.mu.Unlock()

	select {
	case <-r.done:
		return nil
	case <-ctx.Done():
		r.cancel()
		<-r.done
		return ctx.Err()
	}
}
