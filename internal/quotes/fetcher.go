package quotes

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type TwelveDataFetcher struct {
	token string
}

type twelveDataFetchResponse struct {
	Close string `json:"close"`
}

func NewTwelveDataFetcher(token string) *TwelveDataFetcher {
	return &TwelveDataFetcher{
		token: token,
	}
}

func (f *TwelveDataFetcher) Fetch(code string) (Quote, error) {
	resp, err := http.Get(
		fmt.Sprintf(
			"https://api.twelvedata.com/quote?symbol=%s&apikey=%s",
			code,
			f.token,
		),
	)
	if err != nil {
		return "", fmt.Errorf("fetch request failed: %v", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	var data twelveDataFetchResponse
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return "", fmt.Errorf("fetch response decode failed: %v", err)
	}

	return Quote(data.Close), nil
}
