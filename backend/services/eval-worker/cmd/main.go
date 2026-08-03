package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/soorimess/JJE/pkg/database"
	"github.com/soorimess/JJE/pkg/llmclient"
	"github.com/soorimess/JJE/pkg/logger"
	agentpb "github.com/soorimess/JJE/proto/agent"
	evalpb "github.com/soorimess/JJE/proto/evaluation"
	judgepb "github.com/soorimess/JJE/proto/judge"
	resultpb "github.com/soorimess/JJE/proto/result"
	testpb "github.com/soorimess/JJE/proto/test"
	"github.com/soorimess/JJE/services/eval-worker/internal/config"
	"github.com/soorimess/JJE/services/eval-worker/internal/pipeline"
	"github.com/soorimess/JJE/services/eval-worker/internal/worker"
)

var rootCmd = &cobra.Command{
	Use:   "eval-worker",
	Short: "JJE Evaluation Worker",
	RunE:  run,
}

func init() {
	cobra.OnInitialize(pkgcfg.InitViper)
}

func run(cmd *cobra.Command, args []string) error {
	logger.Init("eval-worker")
	defer logger.Sync()

	cfg := config.Load()

	nc, err := database.NewNATSConnection(cfg.NATS)
	if err != nil {
		logger.Log.Fatalw("failed to connect to NATS", "error", err)
	}
	defer nc.Close()

	js, err := database.NewJetStream(nc)
	if err != nil {
		logger.Log.Fatalw("failed to create JetStream", "error", err)
	}

	testConn := mustDial(cfg.TestServiceAddr, "test-service")
	judgeConn := mustDial(cfg.JudgeServiceAddr, "judge-service")
	resultConn := mustDial(cfg.ResultServiceAddr, "result-service")
	evalConn := mustDial(cfg.EvalServiceAddr, "evaluation-service")
	agentConn := mustDial(cfg.AgentServiceAddr, "agent-service")
	defer func() {
		testConn.Close()
		judgeConn.Close()
		resultConn.Close()
		evalConn.Close()
		agentConn.Close()
	}()

	clients := pipeline.Clients{
		Test:   testpb.NewTestServiceClient(testConn),
		Judge:  judgepb.NewJudgeServiceClient(judgeConn),
		Result: resultpb.NewResultServiceClient(resultConn),
		Eval:   evalpb.NewEvaluationServiceClient(evalConn),
		Agent:  agentpb.NewAgentServiceClient(agentConn),
		LLM:    llmclient.NewDefault(),
	}

	p := pipeline.New(clients, cfg.Concurrency)
	w := worker.New(js, p)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		logger.Log.Infow("eval-worker started")
		if err := w.Start(ctx); err != nil {
			logger.Log.Fatalw("worker failed", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Infow("shutting down eval-worker")
	cancel()
	return nil
}

func mustDial(addr, name string) *grpc.ClientConn {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Log.Fatalw("failed to connect", "service", name, "addr", addr, "error", err)
	}
	logger.Log.Infow("connected to service", "service", name, "addr", addr)
	return conn
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
