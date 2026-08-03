package handler

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/soorimess/JJE/services/api-gateway/internal/client"
	"github.com/soorimess/JJE/services/api-gateway/internal/middleware"
)

// corsConfig turns the configured origin list into a CORS policy.
//
// The CORS spec forbids pairing a "*" origin with credentialed requests, and
// browsers reject the combination outright, so wildcard mode drops credentials.
// The API authenticates with a bearer token rather than cookies, so nothing
// depends on them today.
func corsConfig(allowedOrigins []string) cors.Config {
	cfg := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}

	for _, origin := range allowedOrigins {
		if origin == "*" {
			cfg.AllowAllOrigins = true
			cfg.AllowCredentials = false
			return cfg
		}
	}

	cfg.AllowOrigins = allowedOrigins
	return cfg
}

// NewRouter builds the gateway's HTTP router. allowedOrigins comes from
// CORS_ALLOWED_ORIGINS; pass a single "*" to allow any origin.
func NewRouter(clients *client.GRPCClients, allowedOrigins []string) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{
		SkipPaths: []string{"/health"},
	}))
	r.Use(cors.New(corsConfig(allowedOrigins)))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api")

	// ── Public: Auth ─────────────────────────────────────
	authHandler := NewAuthHandler(clients.AuthClient)
	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/ldap-login", authHandler.LdapLogin)
	}

	// ── Protected routes (require JWT) ───────────────────
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(clients.AuthClient))
	{
		// Agents
		if clients.AgentClient != nil {
			agentH := NewAgentHandler(clients.AgentClient)
			agents := protected.Group("/agents")
			{
				agents.POST("", agentH.Create)
				agents.GET("", agentH.List)
				agents.GET("/:id", agentH.Get)
				agents.PUT("/:id", agentH.Update)
				agents.DELETE("/:id", agentH.Delete)
			}

			protected.POST("/llm/models", agentH.FetchLLMModels)

			chainH := NewChainHandler(clients.AgentClient)
			chains := protected.Group("/chains")
			{
				chains.POST("", chainH.Create)
				chains.GET("", chainH.List)
				chains.GET("/:id", chainH.Get)
				chains.PUT("/:id", chainH.Update)
				chains.DELETE("/:id", chainH.Delete)
			}
		}

		// LLM Providers
		if clients.LLMProviderClient != nil {
			providerH := NewLLMProviderHandler(clients.LLMProviderClient)
			providers := protected.Group("/llm-providers")
			{
				providers.POST("", providerH.Create)
				providers.GET("", providerH.List)
				providers.GET("/:id", providerH.Get)
				providers.PUT("/:id", providerH.Update)
				providers.DELETE("/:id", providerH.Delete)
			}
		}

		// Judges
		if clients.JudgeClient != nil {
			judgeH := NewJudgeHandler(clients.JudgeClient)
			judges := protected.Group("/judges")
			{
				judges.POST("", judgeH.Create)
				judges.GET("", judgeH.List)
				judges.GET("/:id", judgeH.Get)
				judges.PUT("/:id", judgeH.Update)
				judges.DELETE("/:id", judgeH.Delete)
			}

			panelH := NewPanelHandler(clients.JudgeClient)
			panels := protected.Group("/judge-panels")
			{
				panels.POST("", panelH.Create)
				panels.GET("", panelH.List)
				panels.GET("/:id", panelH.Get)
				panels.PUT("/:id", panelH.Update)
				panels.DELETE("/:id", panelH.Delete)
			}
		}

		// Scenarios
		if clients.TestClient != nil {
			scenarioH := NewScenarioHandler(clients.TestClient)
			scenarios := protected.Group("/scenarios")
			{
				scenarios.POST("", scenarioH.Create)
				scenarios.GET("", scenarioH.List)
				scenarios.GET("/:id", scenarioH.Get)
				scenarios.PUT("/:id", scenarioH.Update)
				scenarios.DELETE("/:id", scenarioH.Delete)
			}
		}

		// Evaluations
		if clients.EvaluationClient != nil {
			evalH := NewEvaluationHandler(clients.EvaluationClient)
			evals := protected.Group("/evaluations")
			{
				evals.POST("", evalH.Create)
				evals.GET("", evalH.List)
				evals.GET("/:id", evalH.Get)
			}
		}

		// Results
		if clients.ResultClient != nil {
			resultH := NewResultHandler(clients.ResultClient)
			results := protected.Group("/results")
			{
				results.GET("/:id", resultH.Get)
				results.GET("/evaluation/:evalId", resultH.GetByEvaluation)
			}
		}
	}

	return r
}
