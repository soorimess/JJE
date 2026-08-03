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
	pb "github.com/soorimess/JJE/proto/agent"
	llmpb "github.com/soorimess/JJE/proto/llm_provider"
	"github.com/soorimess/JJE/services/agent-service/internal/config"
	"github.com/soorimess/JJE/services/agent-service/internal/handler"
	"github.com/soorimess/JJE/services/agent-service/internal/repository"
)

var rootCmd = &cobra.Command{
	Use:   "agent-service",
	Short: "JJE Agent Service",
	RunE:  run,
}

func init() {
	cobra.OnInitialize(pkgcfg.InitViper)
}

func run(cmd *cobra.Command, args []string) error {
	logger.Init("agent-service")
	defer logger.Sync()

	cfg := config.Load()
	ctx := context.Background()

	pool, err := database.NewPostgresPool(ctx, cfg.DB)
	if err != nil {
		logger.Log.Fatalw("failed to connect to database", "error", err)
	}
	defer pool.Close()

	agentRepo := repository.NewAgentRepository(pool)
	chainRepo := repository.NewChainRepository(pool)
	providerRepo := repository.NewLLMProviderRepository(pool)
	grpcHandler := handler.NewAgentGRPCHandler(agentRepo, chainRepo, providerRepo)
	providerHandler := handler.NewLLMProviderGRPCHandler(providerRepo)

	grpcServer := grpc.NewServer()
	pb.RegisterAgentServiceServer(grpcServer, grpcHandler)
	llmpb.RegisterLLMProviderServiceServer(grpcServer, providerHandler)
	reflection.Register(grpcServer)

	addr := fmt.Sprintf(":%d", cfg.GRPC.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Log.Fatalw("failed to listen", "addr", addr, "error", err)
	}

	go func() {
		logger.Log.Infow("agent-service started", "addr", addr)
		if err := grpcServer.Serve(lis); err != nil {
			logger.Log.Fatalw("grpc serve failed", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Infow("shutting down agent-service")
	grpcServer.GracefulStop()
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
