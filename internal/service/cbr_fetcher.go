package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/CreativeLab/currencyUpdater/internal/entity"
)

type CBRFetcher struct {
	URL string
}

func NewCBRFetcher(url string) *CBRFetcher {
	return &CBRFetcher{URL: url}
}

func (f *CBRFetcher) Fetch() (*entity.CurrencyResponse, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(f.URL)
	if err != nil {
		return nil, fmt.Errorf("error fetching URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var data entity.CurrencyResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("error decoding JSON: %w", err)
	}

	return &data, nil
}
