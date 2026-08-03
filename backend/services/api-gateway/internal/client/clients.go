package client

import (
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/soorimess/JJE/pkg/logger"
	agentpb "github.com/soorimess/JJE/proto/agent"
	authpb "github.com/soorimess/JJE/proto/auth"
	evalpb "github.com/soorimess/JJE/proto/evaluation"
	judgepb "github.com/soorimess/JJE/proto/judge"
	llmpb "github.com/soorimess/JJE/proto/llm_provider"
	resultpb "github.com/soorimess/JJE/proto/result"
	testpb "github.com/soorimess/JJE/proto/test"
	"github.com/soorimess/JJE/services/api-gateway/internal/config"
)

type GRPCClients struct {
	AuthClient        authpb.AuthServiceClient
	AgentClient       agentpb.AgentServiceClient
	LLMProviderClient llmpb.LLMProviderServiceClient
	TestClient        testpb.TestServiceClient
	EvaluationClient  evalpb.EvaluationServiceClient
	JudgeClient       judgepb.JudgeServiceClient
	ResultClient      resultpb.ResultServiceClient

	conns []*grpc.ClientConn
}

func NewGRPCClients(cfg config.Config) (*GRPCClients, error) {
	clients := &GRPCClients{}

	authConn, err := dial(cfg.AuthServiceAddr)
	if err != nil {
		return nil, fmt.Errorf("connect auth-service: %w", err)
	}
	clients.AuthClient = authpb.NewAuthServiceClient(authConn)
	clients.conns = append(clients.conns, authConn)

	agentConn, err := dial(cfg.AgentServiceAddr)
	if err != nil {
		logger.Log.Warnw("agent-service not available yet", "addr", cfg.AgentServiceAddr)
	} else {
		clients.AgentClient = agentpb.NewAgentServiceClient(agentConn)
		clients.LLMProviderClient = llmpb.NewLLMProviderServiceClient(agentConn)
		clients.conns = append(clients.conns, agentConn)
	}

	testConn, err := dial(cfg.TestServiceAddr)
	if err != nil {
		logger.Log.Warnw("test-service not available yet", "addr", cfg.TestServiceAddr)
	} else {
		clients.TestClient = testpb.NewTestServiceClient(testConn)
		clients.conns = append(clients.conns, testConn)
	}

	evalConn, err := dial(cfg.EvaluationServiceAddr)
	if err != nil {
		logger.Log.Warnw("evaluation-service not available yet", "addr", cfg.EvaluationServiceAddr)
	} else {
		clients.EvaluationClient = evalpb.NewEvaluationServiceClient(evalConn)
		clients.conns = append(clients.conns, evalConn)
	}

	judgeConn, err := dial(cfg.JudgeServiceAddr)
	if err != nil {
		logger.Log.Warnw("judge-service not available yet", "addr", cfg.JudgeServiceAddr)
	} else {
		clients.JudgeClient = judgepb.NewJudgeServiceClient(judgeConn)
		clients.conns = append(clients.conns, judgeConn)
	}

	resultConn, err := dial(cfg.ResultServiceAddr)
	if err != nil {
		logger.Log.Warnw("result-service not available yet", "addr", cfg.ResultServiceAddr)
	} else {
		clients.ResultClient = resultpb.NewResultServiceClient(resultConn)
		clients.conns = append(clients.conns, resultConn)
	}

	return clients, nil
}

func (c *GRPCClients) Close() {
	for _, conn := range c.conns {
		_ = conn.Close()
	}
}

func dial(addr string) (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	logger.Log.Infow("gRPC client connected", "addr", addr)
	return conn, nil
}
