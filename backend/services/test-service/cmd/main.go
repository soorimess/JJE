package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/soorimess/JJE/pkg/database"
	"github.com/soorimess/JJE/pkg/logger"
	"github.com/soorimess/JJE/pkg/storage"
	pb "github.com/soorimess/JJE/proto/test"
	"github.com/soorimess/JJE/services/test-service/internal/config"
	"github.com/soorimess/JJE/services/test-service/internal/handler"
	"github.com/soorimess/JJE/services/test-service/internal/repository"
)

var rootCmd = &cobra.Command{
	Use:   "test-service",
	Short: "JJE Test Service",
	RunE:  run,
}

func init() {
	cobra.OnInitialize(pkgcfg.InitViper)
}

func run(cmd *cobra.Command, args []string) error {
	logger.Init("test-service")
	defer logger.Sync()

	cfg := config.Load()
	ctx := context.Background()

	pool, err := database.NewPostgresPool(ctx, cfg.DB)
	if err != nil {
		logger.Log.Fatalw("failed to connect to database", "error", err)
	}
	defer pool.Close()

	repo := repository.NewTestRepository(pool)
	scenarioRepo := repository.NewScenarioRepository(pool)

	var store *storage.MinioStorage
	store, err = storage.NewMinioStorage(cfg.Minio)
	if err != nil {
		logger.Log.Warnw("MinIO unavailable, scenario file storage disabled", "error", err)
	}

	grpcHandler := handler.NewTestGRPCHandler(repo, scenarioRepo, store)

	grpcServer := grpc.NewServer()
	pb.RegisterTestServiceServer(grpcServer, grpcHandler)
	reflection.Register(grpcServer)

	addr := fmt.Sprintf(":%d", cfg.GRPC.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Log.Fatalw("failed to listen", "addr", addr, "error", err)
	}

	go func() {
		logger.Log.Infow("test-service started", "addr", addr)
		if err := grpcServer.Serve(lis); err != nil {
			logger.Log.Fatalw("grpc serve failed", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Infow("shutting down test-service")
	grpcServer.GracefulStop()
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
