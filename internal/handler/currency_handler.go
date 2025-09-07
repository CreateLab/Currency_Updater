package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/CreativeLab/currencyUpdater/internal/repository"
)

type CurrencyHandler struct {
	Repo repository.CurrencyRepository
}

func NewCurrencyHandler(repo repository.CurrencyRepository) *CurrencyHandler {
	return &CurrencyHandler{Repo: repo}
}

// @Summary Получить курс валюты по коду и дате
// @Description Возвращает курс конкретной валюты на указанную дату
// @Tags Currency
// @Param charCode query string true "Код валюты"
// @Param date query string true "Дата YYYY-MM-DD"
// @Success 200 {object} entity.Currency
// @Failure 400 {string} string "invalid date format"
// @Failure 404 {string} string "currency not found"
// @Router /api/currency [get]
func (h *CurrencyHandler) GetCurrencyByCharCode(w http.ResponseWriter, r *http.Request) {
	charCode := r.URL.Query().Get("charCode")
	dateStr := r.URL.Query().Get("date")
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "invalid date format", http.StatusBadRequest)
		return
	}

	currency, err := h.Repo.GetByCharCodeAndDate(r.Context(), charCode, date)
	if err != nil {
		http.Error(w, "currency not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(currency)
}

// @Summary Получить все курсы на дату
// @Description Возвращает все доступные валюты на указанную дату
// @Tags Currency
// @Param date query string true "Дата YYYY-MM-DD"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {string} string "invalid date format"
// @Failure 500 {string} string "failed to fetch currencies"
// @Router /api/currencies [get]
func (h *CurrencyHandler) GetAllCurrencies(w http.ResponseWriter, r *http.Request) {
	dateStr := r.URL.Query().Get("date")
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "invalid date format", http.StatusBadRequest)
		return
	}

	currencies, err := h.Repo.GetAllByDate(r.Context(), date)
	if err != nil {
		http.Error(w, "failed to fetch currencies", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"date":       dateStr,
		"currencies": currencies,
	})
}
