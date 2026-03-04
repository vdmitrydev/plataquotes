package quotes

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var ErrUpdateNotFound = errors.New("update not found")

type UpdateRepository interface {
	Get(id uuid.UUID) (*Update, error)
	GetLatestDone(code string) (*Update, error)
	Save(update *Update) error
}

type QuoteFetcher interface {
	Fetch(code string) (Quote, error)
}

type MainUseCaseManager struct {
	repo    UpdateRepository
	fetcher QuoteFetcher
	logger  Logger
}

func NewMainUseCaseManager(repo UpdateRepository, fetcher QuoteFetcher, logger Logger) *MainUseCaseManager {
	return &MainUseCaseManager{
		repo:    repo,
		fetcher: fetcher,
		logger:  logger,
	}
}

func (s *MainUseCaseManager) UpdateQuote(code string) (uuid.UUID, error) {
	if !s.codeIsInWhitelist(code) {
		return uuid.Nil, NewClientError("code not found")
	}

	update, err := NewUpdate(code)
	if err != nil {
		return uuid.Nil, fmt.Errorf("unable to create update: %v", err)
	}

	err = s.repo.Save(update)
	if err != nil {
		return uuid.Nil, fmt.Errorf("unable to save update: %v", err)
	}

	go s.processUpdate(update)

	return update.id, nil
}

func (s *MainUseCaseManager) GetQuoteByUpdateId(id uuid.UUID) (*Update, error) {
	update, err := s.repo.Get(id)
	if err != nil {
		if errors.Is(err, ErrUpdateNotFound) {
			return nil, NewClientError("update not found")
		}
		return nil, fmt.Errorf("unable to get update from repository: %v", err)
	}

	return update, nil
}

func (s *MainUseCaseManager) GetLatestQuote(code string) (*Update, error) {
	if !s.codeIsInWhitelist(code) {
		return nil, NewClientError("code not found")
	}

	update, err := s.repo.GetLatestDone(code)
	if err != nil {
		if errors.Is(err, ErrUpdateNotFound) {
			return nil, NewClientError("update not found")
		}
		return nil, fmt.Errorf("unable to get update from repository: %v", err)
	}

	return update, nil
}

func (s *MainUseCaseManager) codeIsInWhitelist(code string) bool {
	// map более производительный, но в нашем кейсе читаемость важнее,
	// в реальности whitelist будет браться из конфига или БД
	whitelist := []string{
		"EUR/USD",
		"EUR/MXN",
		"USD/MXN",
	}

	for _, c := range whitelist {
		if c == code {
			return true
		}
	}
	return false
}

func (s *MainUseCaseManager) processUpdate(update *Update) {
	quote, err := s.fetcher.Fetch(update.code)
	if err != nil {
		s.logger.Error(fmt.Sprintf("unable fetch quote: %v", err))
	}

	err = update.Finish(quote)
	if err != nil {
		s.logger.Error(fmt.Sprintf("unable to finish update after processing: %v", err))
		return
	}

	err = s.repo.Save(update)
	if err != nil {
		s.logger.Error(fmt.Sprintf("unable to save update after processing: %v", err))
	}
}
