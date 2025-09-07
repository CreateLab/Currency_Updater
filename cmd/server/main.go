package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/CreativeLab/currencyUpdater/internal/config"
	"github.com/CreativeLab/currencyUpdater/internal/db"
	"github.com/CreativeLab/currencyUpdater/internal/entity"
	"github.com/CreativeLab/currencyUpdater/internal/handler"
	"github.com/CreativeLab/currencyUpdater/internal/repository"
	"github.com/CreativeLab/currencyUpdater/internal/service"

	_ "github.com/CreativeLab/currencyUpdater/cmd/server/docs"
)

func main() {
	cfg, err := config.LoadConfig("config.json")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.DB.Host, cfg.DB.User, cfg.DB.Password, cfg.DB.DBName, cfg.DB.Port, cfg.DB.SSLMode,
	)
	database := db.Connect(dsn)

	db.RunMigrations(database)

	repo := repository.NewPsqlCurrencyRepository(database)
	fetcher := service.NewCBRFetcher(cfg.CurrencyLink)

	ctx := context.Background()
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()

		for range ticker.C {
			updateCurrencies(ctx, fetcher, repo)
		}
	}()

	currencyHandler := handler.NewCurrencyHandler(repo)

	http.HandleFunc("/api/currency", currencyHandler.GetCurrencyByCharCode)
	http.HandleFunc("/api/currencies", currencyHandler.GetAllCurrencies)

	http.Handle("/swagger/", httpSwagger.WrapHandler)

	fmt.Printf("Server listening on port %d\n", cfg.Server.Port)
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

func updateCurrencies(ctx context.Context, fetcher *service.CBRFetcher, repo *repository.PsqlCurrencyRepository) {
	data, err := fetcher.Fetch()
	if err != nil {
		log.Printf("failed to fetch currencies: %v", err)
		return
	}

	for _, item := range data.Valute {
		dbCurrency := entity.Currency{
			CharCode: item.CharCode,
			Date:     data.Date,
			Nominal:  item.Nominal,
			Name:     item.Name,
			Value:    item.Value,
			Previous: item.Previous,
		}

		if err := repo.Save(ctx, dbCurrency); err != nil {
			log.Printf("failed to save currency %s: %v", item.CharCode, err)
		}
	}

	log.Printf("Updated %d currencies", len(data.Valute))
}
