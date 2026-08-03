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
	"github.com/soorimess/JJE/pkg/llmclient"
	"github.com/soorimess/JJE/pkg/logger"
	pb "github.com/soorimess/JJE/proto/judge"
	"github.com/soorimess/JJE/services/judge-service/internal/config"
	"github.com/soorimess/JJE/services/judge-service/internal/handler"
	"github.com/soorimess/JJE/services/judge-service/internal/repository"
	"github.com/soorimess/JJE/services/judge-service/internal/service"
)

var rootCmd = &cobra.Command{
	Use:   "judge-service",
	Short: "JJE Judge Service",
	RunE:  run,
}

func init() {
	cobra.OnInitialize(pkgcfg.InitViper)
}

func run(cmd *cobra.Command, args []string) error {
	logger.Init("judge-service")
	defer logger.Sync()

	cfg := config.Load()

	pool, err := database.NewPostgresPool(context.Background(), cfg.DB)
	if err != nil {
		logger.Log.Fatalw("failed to connect to database", "error", err)
	}
	defer pool.Close()

	repo := repository.NewJudgeRepository(pool)
	panelRepo := repository.NewPanelRepository(pool)
	llm := llmclient.NewDefault()
	judgeSvc := service.NewJudgeService(llm, cfg, repo, panelRepo)
	grpcHandler := handler.NewJudgeGRPCHandler(judgeSvc, repo, panelRepo)

	grpcServer := grpc.NewServer()
	pb.RegisterJudgeServiceServer(grpcServer, grpcHandler)
	reflection.Register(grpcServer)

	addr := fmt.Sprintf(":%d", cfg.GRPC.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Log.Fatalw("failed to listen", "addr", addr, "error", err)
	}

	go func() {
		logger.Log.Infow("judge-service started", "addr", addr)
		if err := grpcServer.Serve(lis); err != nil {
			logger.Log.Fatalw("grpc serve failed", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Infow("shutting down judge-service")
	grpcServer.GracefulStop()
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
