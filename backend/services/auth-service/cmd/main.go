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
	"github.com/soorimess/JJE/pkg/jwt"
	"github.com/soorimess/JJE/pkg/logger"
	pb "github.com/soorimess/JJE/proto/auth"
	"github.com/soorimess/JJE/services/auth-service/internal/config"
	"github.com/soorimess/JJE/services/auth-service/internal/handler"
	"github.com/soorimess/JJE/services/auth-service/internal/repository"
	"github.com/soorimess/JJE/services/auth-service/internal/service"
)

var rootCmd = &cobra.Command{
	Use:   "auth-service",
	Short: "JJE Auth Service",
	RunE:  run,
}

func init() {
	cobra.OnInitialize(pkgcfg.InitViper)
}

func run(cmd *cobra.Command, args []string) error {
	logger.Init("auth-service")
	defer logger.Sync()

	cfg := config.Load()

	if err := cfg.JWT.Validate(); err != nil {
		logger.Log.Fatalw("invalid JWT configuration", "error", err)
	}
	if cfg.JWT.UsingDefaultSecret() {
		logger.Log.Warnw("using the placeholder JWT secret — acceptable for local development only; " +
			"set JWT_SECRET and APP_ENV=production before deploying")
	}

	ctx := context.Background()

	pool, err := database.NewPostgresPool(ctx, cfg.DB)
	if err != nil {
		logger.Log.Fatalw("failed to connect to database", "error", err)
	}
	defer pool.Close()

	jwtManager := jwt.NewManager(cfg.JWT)
	userRepo := repository.NewUserRepository(pool)
	ldapClient := service.NewLDAPClient(cfg.LDAP)
	if ldapClient.Enabled() {
		logger.Log.Infow("LDAP authentication enabled", "url", cfg.LDAP.URL, "base_dn", cfg.LDAP.BaseDN)
	}
	authSvc := service.NewAuthService(userRepo, jwtManager, ldapClient)
	grpcHandler := handler.NewAuthGRPCHandler(authSvc)

	grpcServer := grpc.NewServer()
	pb.RegisterAuthServiceServer(grpcServer, grpcHandler)
	reflection.Register(grpcServer)

	addr := fmt.Sprintf(":%d", cfg.GRPC.Port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		logger.Log.Fatalw("failed to listen", "addr", addr, "error", err)
	}

	go func() {
		logger.Log.Infow("auth-service started", "addr", addr)
		if err := grpcServer.Serve(lis); err != nil {
			logger.Log.Fatalw("grpc serve failed", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Infow("shutting down auth-service")
	grpcServer.GracefulStop()
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
