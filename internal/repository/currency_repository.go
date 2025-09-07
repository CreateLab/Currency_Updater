package repository

import (
	"context"
	"time"

	"github.com/CreativeLab/currencyUpdater/internal/entity"
)

type CurrencyRepository interface {
	Save(ctx context.Context, currency entity.Currency) error
	GetByCharCodeAndDate(ctx context.Context, charCode string, date time.Time) (*entity.Currency, error)
	GetAllByDate(ctx context.Context, date time.Time) ([]entity.Currency, error)
}
