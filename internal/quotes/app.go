package quotes

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
)

type App struct{}

func NewApp() *App {
	return &App{}
}

func (a *App) Run() {
	logger := NewConsoleLogger()

	connStr := fmt.Sprintf(
		"postgresql://%s:%s@%s/%s?sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_NAME"),
	)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		logger.Error(fmt.Sprintf("failed to open db: %v", err))
		return
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error(fmt.Sprintf("failed to close db: %v", err))
		}
	}()

	repo := NewPgUpdateRepository(db)
	fetcher := NewTwelveDataFetcher(os.Getenv("TWELVEDATA_TOKEN"))
	useCaseManager := NewMainUseCaseManager(repo, fetcher, logger)
	handler := NewHTTPHandler(useCaseManager, logger)

	http.HandleFunc("/update", handler.HandleUpdateQuoteRequest)
	http.HandleFunc("/quote", handler.HandleGetQuoteByUpdateIdRequest)
	http.HandleFunc("/latest", handler.HandleGetLatestQuoteRequest)

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		logger.Error(fmt.Sprintf("http server crashed: %v", err))
	}
}
