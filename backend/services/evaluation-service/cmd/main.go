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
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"

	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/soorimess/JJE/pkg/database"
	"github.com/soorimess/JJE/pkg/logger"
	evalpb "github.com/soorimess/JJE/proto/evaluation"
	testpb "github.com/soorimess/JJE/proto/test"
	svcconfig "github.com/soorimess/JJE/services/evaluation-service/internal/config"
	"github.com/soorimess/JJE/services/evaluation-service/internal/handler"
	"github.com/soorimess/JJE/services/evaluation-service/internal/repository"
	"github.com/soorimess/JJE/services/evaluation-service/internal/service"
)

var rootCmd = &cobra.Command{
	Use:   "evaluation-service",
	Short: "JJE Evaluation Service",
	RunE:  run,
}

func init() {
	cobra.OnInitialize(pkgcfg.InitViper)
}

func run(cmd *cobra.Command, args []string) error {
	logger.Init("evaluation-service")
	defer logger.Sync()

	cfg := svcconfig.Load()
	ctx := context.Background()

	pool, err := database.NewPostgresPool(ctx, cfg.DB)
	if err != nil {
		logger.Log.Fatalw("failed to connect to database", "error", err)
	}
	defer pool.Close()

	nc, err := database.NewNATSConnection(cfg.NATS)
	if err != nil {
		logger.Log.Fatalw("failed to connect to NATS", "error", err)
	}
	defer nc.Close()

	js, err := database.NewJetStream(nc)
	if err != nil {
		logger.Log.Fatalw("failed to create JetStream", "error", err)
	}

	queue, err := service.NewQueueProducer(js)
	if err != nil {
		logger.Log.Fatalw("failed to create queue producer", "error", err)
	}

	testAddr := pkgcfg.GetEnv("TEST_SERVICE_ADDR", "localhost:50053")
	var testClient testpb.TestServiceClient
	testConn, err := grpc.NewClient(testAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Log.Warnw("test-service not reachable", "addr", testAddr)
	} else {
		testClient = testpb.NewTestServiceClient(testConn)
		defer testConn.Close()
	}

	repo := repository.NewEvalRepository(pool)
	grpcHandler := handler.NewEvalGRPCHandler(repo, queue, testClient)

	grpcServer := grpc.NewServer()
	evalpb.RegisterEvaluationServiceServer(grpcServer, grpcHandler)
	reflection.Register(grpcServer)

	addr := fmt.Sprintf(":%d", cfg.GRPC.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Log.Fatalw("failed to listen", "addr", addr, "error", err)
	}

	go func() {
		logger.Log.Infow("evaluation-service started", "addr", addr)
		if err := grpcServer.Serve(lis); err != nil {
			logger.Log.Fatalw("grpc serve failed", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Infow("shutting down evaluation-service")
	grpcServer.GracefulStop()
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
