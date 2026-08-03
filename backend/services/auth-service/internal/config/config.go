package config

import (
	pkgcfg "github.com/soorimess/JJE/pkg/config"
	"github.com/spf13/viper"
)

type Config struct {
	GRPC pkgcfg.GRPCConfig
	DB   pkgcfg.DBConfig
	JWT  pkgcfg.JWTConfig
	LDAP pkgcfg.LDAPConfig
}

func Load() Config {
	viper.SetDefault("AUTH_GRPC_PORT", 50051)
	viper.SetDefault("LDAP_USER_FILTER", "(uid=%s)")
	viper.SetDefault("LDAP_EMAIL_ATTR", "mail")
	viper.SetDefault("LDAP_NAME_ATTR", "cn")
	return Config{
		GRPC: pkgcfg.GRPCConfig{
			Port: viper.GetInt("AUTH_GRPC_PORT"),
		},
		DB:   pkgcfg.LoadDBConfig(),
		JWT:  pkgcfg.LoadJWTConfig(),
		LDAP: pkgcfg.LoadLDAPConfig(),
	}
}
