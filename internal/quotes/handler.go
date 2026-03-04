package quotes

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type UseCaseManager interface {
	UpdateQuote(code string) (uuid.UUID, error)
	GetQuoteByUpdateId(id uuid.UUID) (*Update, error)
	GetLatestQuote(code string) (*Update, error)
}

type HTTPHandler struct {
	useCaseManager UseCaseManager
	logger         Logger
}

func NewHTTPHandler(useCaseManager UseCaseManager, logger Logger) *HTTPHandler {
	return &HTTPHandler{
		useCaseManager: useCaseManager,
		logger:         logger,
	}
}

func (h *HTTPHandler) handle(cb func(*http.Request) (any, error), w http.ResponseWriter, r *http.Request) {
	defer func() {
		err := recover()
		if err != nil {
			h.logger.Error(fmt.Sprintf("panic recovered: %v", err))
			_ = json.NewEncoder(w).Encode(response{"server error", nil})
		}
	}()

	result, err := cb(r)

	resp := response{"", result}
	if err != nil {
		if ce, ok := errors.AsType[*ClientError](err); ok {
			resp.Error = ce.Error()
		} else {
			resp.Error = "server error"
			h.logger.Error(err.Error())
		}
	}

	_ = json.NewEncoder(w).Encode(resp)
}

func (h *HTTPHandler) HandleUpdateQuoteRequest(w http.ResponseWriter, r *http.Request) {
	h.handle(func(r *http.Request) (any, error) {
		id, err := h.useCaseManager.UpdateQuote(r.URL.Query().Get("code"))
		if err != nil {
			return nil, fmt.Errorf("error creating update: %w", err)
		}

		return struct {
				UpdateId string `json:"update_id"`
			}{
				id.String(),
			},
			nil
	}, w, r)
}

func (h *HTTPHandler) HandleGetQuoteByUpdateIdRequest(w http.ResponseWriter, r *http.Request) {
	h.handle(func(r *http.Request) (any, error) {
		id, err := uuid.Parse(r.URL.Query().Get("id"))
		if err != nil {
			return nil, NewClientError("invalid id")
		}

		update, err := h.useCaseManager.GetQuoteByUpdateId(id)
		if err != nil {
			return nil, fmt.Errorf("error getting update: %w", err)
		}

		return h.getUpdateData(update), nil
	}, w, r)
}

func (h *HTTPHandler) HandleGetLatestQuoteRequest(w http.ResponseWriter, r *http.Request) {
	h.handle(func(r *http.Request) (any, error) {
		code := r.URL.Query().Get("code")
		update, err := h.useCaseManager.GetLatestQuote(code)
		if err != nil {
			return nil, fmt.Errorf("error getting update: %w", err)
		}

		return h.getUpdateData(update), nil
	}, w, r)
}

func (h *HTTPHandler) getUpdateData(u *Update) updateData {
	return updateData{u.status, u.quote, u.finishedAt}
}

type updateData struct {
	Status    UpdateStatus `json:"status"`
	Quote     Quote        `json:"quote"`
	UpdatedAt time.Time    `json:"updated_at"`
}

type response struct {
	Error string      `json:"error"`
	Data  interface{} `json:"data"`
}
