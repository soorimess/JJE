package config

import (
	"strings"

	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/spf13/viper"
)

type Config struct {
	HTTP pkgcfg.HTTPConfig

	AuthServiceAddr       string
	AgentServiceAddr      string
	TestServiceAddr       string
	EvaluationServiceAddr string
	JudgeServiceAddr      string
	ResultServiceAddr     string

	// CORSAllowedOrigins is the browser origins allowed to call this gateway.
	// A single "*" entry allows every origin and disables credentialed requests.
	CORSAllowedOrigins []string
}

func Load() Config {
	viper.AutomaticEnv()

	viper.SetDefault("API_HTTP_PORT", 8080)
	viper.SetDefault("CORS_ALLOWED_ORIGINS", "http://localhost:4200,http://localhost:5173")
	viper.SetDefault("AUTH_SERVICE_ADDR", "localhost:50051")
	viper.SetDefault("AGENT_SERVICE_ADDR", "localhost:50052")
	viper.SetDefault("TEST_SERVICE_ADDR", "localhost:50053")
	viper.SetDefault("EVALUATION_SERVICE_ADDR", "localhost:50054")
	viper.SetDefault("JUDGE_SERVICE_ADDR", "localhost:50055")
	viper.SetDefault("RESULT_SERVICE_ADDR", "localhost:50056")

	return Config{
		HTTP: pkgcfg.HTTPConfig{
			Port: viper.GetInt("API_HTTP_PORT"),
		},
		AuthServiceAddr:       viper.GetString("AUTH_SERVICE_ADDR"),
		AgentServiceAddr:      viper.GetString("AGENT_SERVICE_ADDR"),
		TestServiceAddr:       viper.GetString("TEST_SERVICE_ADDR"),
		EvaluationServiceAddr: viper.GetString("EVALUATION_SERVICE_ADDR"),
		JudgeServiceAddr:      viper.GetString("JUDGE_SERVICE_ADDR"),
		ResultServiceAddr:     viper.GetString("RESULT_SERVICE_ADDR"),
		CORSAllowedOrigins:    splitAndTrim(viper.GetString("CORS_ALLOWED_ORIGINS")),
	}
}

func splitAndTrim(csv string) []string {
	var out []string
	for _, part := range strings.Split(csv, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
