package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/mineamihai2001/balance/api"
	"github.com/mineamihai2001/balance/lib/env"
	"github.com/mineamihai2001/balance/lib/logger"
	mongolib "github.com/mineamihai2001/balance/lib/mongo"
	"github.com/rs/zerolog/log"
)

func main() {
	logger.ConfigureLogger()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := mongolib.Connect(ctx)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to mongodb")
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(shutdownCtx)
	}()

	if err := mongolib.EnsureIndexes(ctx, client); err != nil {
		log.Warn().Err(err).Msg("failed to ensure mongodb indexes")
	}

	r := api.CreateRouter(client)

	srv := &http.Server{
		Addr:              ":" + env.Config.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info().Str("port", env.Config.Port).Msg("balance server is running")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("server listen error")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("shutting down balance server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
	}
}
