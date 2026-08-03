package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/soorimess/JJE/pkg/logger"
	"github.com/soorimess/JJE/services/api-gateway/internal/client"
	"github.com/soorimess/JJE/services/api-gateway/internal/config"
	"github.com/soorimess/JJE/services/api-gateway/internal/handler"
)

var rootCmd = &cobra.Command{
	Use:   "api-gateway",
	Short: "JJE API Gateway",
	RunE:  run,
}

func init() {
	cobra.OnInitialize(pkgcfg.InitViper)
}

func run(cmd *cobra.Command, args []string) error {
	logger.Init("api-gateway")
	defer logger.Sync()

	cfg := config.Load()

	clients, err := client.NewGRPCClients(cfg)
	if err != nil {
		logger.Log.Fatalw("failed to create gRPC clients", "error", err)
	}
	defer clients.Close()

	router := handler.NewRouter(clients, cfg.CORSAllowedOrigins)

	addr := fmt.Sprintf(":%d", cfg.HTTP.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Log.Infow("api-gateway started", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatalw("listen failed", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Infow("shutting down api-gateway")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Errorw("server shutdown error", "error", err)
	}
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
