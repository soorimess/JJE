package config

import (
	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/spf13/viper"
)

type Config struct {
	GRPC pkgcfg.GRPCConfig
	DB   pkgcfg.DBConfig
	NATS pkgcfg.NATSConfig
}

func Load() Config {
	viper.SetDefault("EVALUATION_GRPC_PORT", 50054)
	return Config{
		GRPC: pkgcfg.GRPCConfig{Port: viper.GetInt("EVALUATION_GRPC_PORT")},
		DB:   pkgcfg.LoadDBConfig(),
		NATS: pkgcfg.LoadNATSConfig(),
	}
}
