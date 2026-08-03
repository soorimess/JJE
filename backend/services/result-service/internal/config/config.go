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
	viper.SetDefault("RESULT_GRPC_PORT", 50056)
	return Config{
		GRPC: pkgcfg.GRPCConfig{Port: viper.GetInt("RESULT_GRPC_PORT")},
		DB:   pkgcfg.LoadDBConfig(),
	}
}
