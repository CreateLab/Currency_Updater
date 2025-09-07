package service

import "github.com/CreativeLab/currencyUpdater/internal/entity"

// CurrencyFetcherInterface — интерфейс для получения валют
type CurrencyFetcherInterface interface {
	Fetch() (*entity.CurrencyResponse, error)
}
