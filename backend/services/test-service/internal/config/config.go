package config

import (
	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/spf13/viper"
)

type Config struct {
	GRPC  pkgcfg.GRPCConfig
	DB    pkgcfg.DBConfig
	Minio pkgcfg.MinioConfig
}

func Load() Config {
	viper.AutomaticEnv()
	viper.SetDefault("TEST_GRPC_PORT", 50053)

	return Config{
		GRPC:  pkgcfg.GRPCConfig{Port: viper.GetInt("TEST_GRPC_PORT")},
		DB:    pkgcfg.LoadDBConfig(),
		Minio: pkgcfg.LoadMinioConfig(),
	}
}
