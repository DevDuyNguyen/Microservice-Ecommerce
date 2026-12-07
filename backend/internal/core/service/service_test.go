package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"notification-service/internal/core/domain"
	"notification-service/internal/core/port/in"
	"notification-service/internal/core/port/out"
)

// ---- fakes for the outbound ports ----

type fakeRepo struct {
	mu    sync.Mutex
	items map[string]domain.Notification
}

func newFakeRepo() *fakeRepo { return &fakeRepo{items: map[string]domain.Notification{}} }

func (r *fakeRepo) Create(_ context.Context, n *domain.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[n.ID] = *n
	return nil
}

func (r *fakeRepo) GetByID(_ context.Context, id string) (*domain.Notification, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.items[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return &n, nil
}

func (r *fakeRepo) List(context.Context, domain.ListFilter) ([]domain.Notification, error) {
	return nil, nil
}

func (r *fakeRepo) Update(ctx context.Context, n *domain.Notification) error { return r.Create(ctx, n) }

type fakePublisher struct {
	err       error
	published []string
}

func (p *fakePublisher) PublishCreated(_ context.Context, n *domain.Notification) error {
	if p.err != nil {
		return p.err
	}
	p.published = append(p.published, n.ID)
	return nil
}

type fakeSender struct {
	err   error
	calls int
}

func (s *fakeSender) Channel() domain.Channel { return domain.ChannelEmail }
func (s *fakeSender) Send(context.Context, *domain.Notification) error {
	s.calls++
	return s.err
}

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

func seed(t *testing.T, repo *fakeRepo) *domain.Notification {
	t.Helper()
	n, err := domain.NewNotification(domain.ChannelEmail, "a@b.com", "Hi", "Hello", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	_ = repo.Create(context.Background(), n)
	return n
}

// ---- NotificationService ----

func TestCreatePublishes(t *testing.T) {
	repo, pub := newFakeRepo(), &fakePublisher{}
	svc := NewNotificationService(repo, pub)

	n, err := svc.Create(context.Background(), in.CreateNotificationCommand{
		Channel: domain.ChannelSMS, Recipient: "+84901234567", Body: "otp 1234",
	})
	if err != nil {
		t.Fatal(err)
	}
	if n.Status != domain.StatusPending {
		t.Fatalf("status = %s, want pending", n.Status)
	}
	if len(pub.published) != 1 || pub.published[0] != n.ID {
		t.Fatalf("published = %v", pub.published)
	}
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	svc := NewNotificationService(newFakeRepo(), &fakePublisher{})
	_, err := svc.Create(context.Background(), in.CreateNotificationCommand{
		Channel: domain.ChannelEmail, Recipient: "not-an-email", Body: "x",
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
}

func TestCreateQueueDown(t *testing.T) {
	repo := newFakeRepo()
	svc := NewNotificationService(repo, &fakePublisher{err: errors.New("broker down")})

	n, err := svc.Create(context.Background(), in.CreateNotificationCommand{
		Channel: domain.ChannelEmail, Recipient: "a@b.com", Body: "x",
	})
	if !errors.Is(err, domain.ErrQueueUnavailable) {
		t.Fatalf("err = %v, want ErrQueueUnavailable", err)
	}
	if n == nil {
		t.Fatal("expected stored notification to be returned")
	}
}

// ---- DeliveryService ----

func TestDeliverSuccess(t *testing.T) {
	repo, sender := newFakeRepo(), &fakeSender{}
	n := seed(t, repo)
	svc := NewDeliveryService(repo, []out.Sender{sender}, 3, discard)

	if err := svc.Deliver(context.Background(), n.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := repo.GetByID(context.Background(), n.ID)
	if got.Status != domain.StatusSent || got.SentAt == nil {
		t.Fatalf("got %+v, want sent", got)
	}
}

func TestDeliverFailureRetriesThenGivesUp(t *testing.T) {
	repo, sender := newFakeRepo(), &fakeSender{err: errors.New("smtp down")}
	n := seed(t, repo)
	svc := NewDeliveryService(repo, []out.Sender{sender}, 2, discard)

	if err := svc.Deliver(context.Background(), n.ID); !errors.Is(err, in.ErrRetryLater) {
		t.Fatalf("attempt 1: err = %v, want ErrRetryLater", err)
	}
	if err := svc.Deliver(context.Background(), n.ID); !errors.Is(err, in.ErrGiveUp) {
		t.Fatalf("attempt 2: err = %v, want ErrGiveUp", err)
	}
	got, _ := repo.GetByID(context.Background(), n.ID)
	if got.Status != domain.StatusFailed || got.Attempts != 2 {
		t.Fatalf("got status=%s attempts=%d, want failed/2", got.Status, got.Attempts)
	}
}

func TestDeliverCircuitOpenDoesNotCountAttempt(t *testing.T) {
	repo, sender := newFakeRepo(), &fakeSender{err: out.ErrSenderUnavailable}
	n := seed(t, repo)
	svc := NewDeliveryService(repo, []out.Sender{sender}, 1, discard)

	if err := svc.Deliver(context.Background(), n.ID); !errors.Is(err, in.ErrRetryLater) {
		t.Fatalf("err = %v, want ErrRetryLater", err)
	}
	got, _ := repo.GetByID(context.Background(), n.ID)
	if got.Attempts != 0 || got.Status != domain.StatusPending {
		t.Fatalf("got status=%s attempts=%d, want pending/0", got.Status, got.Attempts)
	}
}

func TestDeliverIsIdempotent(t *testing.T) {
	repo, sender := newFakeRepo(), &fakeSender{}
	n := seed(t, repo)
	svc := NewDeliveryService(repo, []out.Sender{sender}, 3, discard)

	_ = svc.Deliver(context.Background(), n.ID)
	_ = svc.Deliver(context.Background(), n.ID)

	if sender.calls != 1 {
		t.Fatalf("sender called %d times, want 1", sender.calls)
	}
}

func TestDeliverNotFound(t *testing.T) {
	svc := NewDeliveryService(newFakeRepo(), nil, 3, discard)
	if err := svc.Deliver(context.Background(), "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}
