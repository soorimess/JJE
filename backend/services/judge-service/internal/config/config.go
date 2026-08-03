package config

import (
	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/spf13/viper"
)

type JudgeAgentConfig struct {
	Endpoint    string
	Model       string
	Token       string
	Prompt      string
	Temperature float64
}

type Config struct {
	DB         pkgcfg.DBConfig
	GRPC       pkgcfg.GRPCConfig
	JudgeCount int
	Judges     []JudgeAgentConfig
	FinalJudge JudgeAgentConfig
}

func Load() Config {
	viper.AutomaticEnv()

	viper.SetDefault("JUDGE_LLM_ENDPOINT", "http://localhost:11434/v1/chat/completions")
	viper.SetDefault("JUDGE_LLM_MODEL", "")
	viper.SetDefault("JUDGE_COUNT", 3)
	viper.SetDefault("JUDGE_GRPC_PORT", 50055)

	endpoint := viper.GetString("JUDGE_LLM_ENDPOINT")
	model := viper.GetString("JUDGE_LLM_MODEL")
	judgeCount := viper.GetInt("JUDGE_COUNT")

	judges := make([]JudgeAgentConfig, judgeCount)
	for i := range judges {
		judges[i] = JudgeAgentConfig{Endpoint: endpoint, Model: model, Temperature: 0.0}
	}

	return Config{
		DB:         pkgcfg.LoadDBConfig(),
		GRPC:       pkgcfg.GRPCConfig{Port: viper.GetInt("JUDGE_GRPC_PORT")},
		JudgeCount: judgeCount,
		Judges:     judges,
		FinalJudge: JudgeAgentConfig{Endpoint: endpoint, Model: model, Temperature: 0.0},
	}
}
