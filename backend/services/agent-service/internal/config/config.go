package config

import (
	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/spf13/viper"
)

type Config struct {
	GRPC pkgcfg.GRPCConfig
	DB   pkgcfg.DBConfig
}

func Load() Config {
	viper.SetDefault("AGENT_GRPC_PORT", 50052)
	return Config{
		GRPC: pkgcfg.GRPCConfig{Port: viper.GetInt("AGENT_GRPC_PORT")},
		DB:   pkgcfg.LoadDBConfig(),
	}
}
