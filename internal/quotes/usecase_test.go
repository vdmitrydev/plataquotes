package quotes

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestUpdateQuote(t *testing.T) {
	repo := &testRepo{}
	manager := NewMainUseCaseManager(repo, &testFetcher{}, &testLogger{})
	id, err := manager.UpdateQuote("USD/MXN")

	// костыли из-за неоптимального механизма обработки в фоне,
	// можно было еще сделать тест через каналы, но не стал усложнять, не хватает времени
	time.Sleep(100 * time.Millisecond)

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}

	if id != repo.update.id {
		t.Errorf("expected %v, got %v", repo.update.id, id)
	}

	if "USD/MXN" != repo.update.code {
		t.Errorf("expected USD/MXN, got %v", repo.update.code)
	}

	if UpdateStatusDone != repo.update.status {
		t.Errorf("expected status done, got %v", repo.update.status)
	}

	if "123" != repo.update.quote {
		t.Errorf("expected 123, got %v", repo.update.quote)
	}
}

type testRepo struct {
	update *Update
}

func (r *testRepo) Get(id uuid.UUID) (*Update, error) {
	return &Update{}, nil
}
func (r *testRepo) GetLatestDone(code string) (*Update, error) {
	return &Update{}, nil
}
func (r *testRepo) Save(update *Update) error {
	r.update = update
	return nil
}

type testFetcher struct{}

func (f *testFetcher) Fetch(code string) (Quote, error) {
	return "123", nil
}

type testLogger struct{}

func (logger *testLogger) Error(msg string) {}
