package repository

import (
	"context"
	"time"

	"github.com/CreativeLab/currencyUpdater/internal/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PsqlCurrencyRepository struct {
	db *gorm.DB
}

func NewPsqlCurrencyRepository(db *gorm.DB) *PsqlCurrencyRepository {
	return &PsqlCurrencyRepository{db: db}
}

func (r *PsqlCurrencyRepository) Save(ctx context.Context, currency entity.Currency) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "char_code"}, {Name: "date"}},
		UpdateAll: true, // обновляет все поля при конфликте
	}).Create(&currency).Error
}

func (r *PsqlCurrencyRepository) GetByCharCodeAndDate(ctx context.Context, charCode string, date time.Time) (*entity.Currency, error) {
	var currency entity.Currency
	start := date
	end := date.Add(24 * time.Hour)
	err := r.db.WithContext(ctx).Where("char_code = ? AND date >= ? AND date < ?", charCode, start, end).First(&currency).Error
	if err != nil {
		return nil, err
	}
	return &currency, nil
}

func (r *PsqlCurrencyRepository) GetAllByDate(ctx context.Context, date time.Time) ([]entity.Currency, error) {
	var currencies []entity.Currency
	start := date
	end := date.Add(24 * time.Hour)
	err := r.db.WithContext(ctx).
		Where("date >= ? AND date < ?", start, end).
		Find(&currencies).Error
	if err != nil {
		return nil, err
	}
	return currencies, nil
}
