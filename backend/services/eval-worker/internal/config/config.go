package config

import (
	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/spf13/viper"
)

type Config struct {
	NATS              pkgcfg.NATSConfig
	TestServiceAddr   string
	JudgeServiceAddr  string
	ResultServiceAddr string
	EvalServiceAddr   string
	AgentServiceAddr  string
	Concurrency       int
}

func Load() Config {
	viper.AutomaticEnv()

	viper.SetDefault("TEST_SERVICE_ADDR", "localhost:50053")
	viper.SetDefault("JUDGE_SERVICE_ADDR", "localhost:50055")
	viper.SetDefault("RESULT_SERVICE_ADDR", "localhost:50056")
	viper.SetDefault("EVALUATION_SERVICE_ADDR", "localhost:50054")
	viper.SetDefault("AGENT_SERVICE_ADDR", "localhost:50052")
	viper.SetDefault("WORKER_CONCURRENCY", 5)

	return Config{
		NATS:              pkgcfg.LoadNATSConfig(),
		TestServiceAddr:   viper.GetString("TEST_SERVICE_ADDR"),
		JudgeServiceAddr:  viper.GetString("JUDGE_SERVICE_ADDR"),
		ResultServiceAddr: viper.GetString("RESULT_SERVICE_ADDR"),
		EvalServiceAddr:   viper.GetString("EVALUATION_SERVICE_ADDR"),
		AgentServiceAddr:  viper.GetString("AGENT_SERVICE_ADDR"),
		Concurrency:       viper.GetInt("WORKER_CONCURRENCY"),
	}
}
