package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/Victor118/ads-kafka/ads/internal/cmd/ads-api/dao/postgres"
	"github.com/Victor118/ads-kafka/ads/internal/cmd/ads-api/http"
	"github.com/Victor118/ads-kafka/ads/internal/cmd/ads-api/identity/cache"
	"github.com/Victor118/ads-kafka/ads/internal/cmd/ads-api/identity/userapi"
	"github.com/Victor118/ads-kafka/ads/internal/cmd/ads-api/usecase"
	"github.com/Victor118/ads-kafka/common/httpserver"
	"github.com/Victor118/ads-kafka/users/pkg/api"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	ctx := context.Background()
	cfg := Load()

	adDAO, err := postgres.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() {
		if err := adDAO.Close(); err != nil {
			slog.Error("unable to close the database", "error", err)
		}
	}()

	usersClient := api.NewClient(cfg.IdentityURL, cfg.IdentityTimeout)
	identities := cache.New(userapi.New(usersClient), cfg.IdentityCacheSize, cfg.IdentityCacheTTL)

	router := http.NewRouter(http.Usecases{
		CreateAd:  usecase.NewCreateAdFunc(adDAO),
		GetAd:     usecase.NewGetAdByIDFunc(adDAO, identities, logger),
		ListAds:   usecase.NewListAdsFunc(adDAO),
		DeleteAd:  usecase.NewDeleteAdFunc(adDAO),
		ImportAds: usecase.NewImportAdsFunc(adDAO),
	})

	return httpserver.Run(ctx, cfg.HTTPAddr, router)
}
