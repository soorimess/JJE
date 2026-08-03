package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// DefaultJWTSecret is the placeholder shipped in .env.example and
// docker-compose.yml. Services refuse to start with it when APP_ENV=production.
const DefaultJWTSecret = "change-me-in-production"

// InitViper sets up Viper to read from .env file and environment variables.
// Call once at startup (typically from cobra.OnInitialize).
func InitViper() {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")
	_ = viper.ReadInConfig() // ignore error if .env doesn't exist

	viper.AutomaticEnv()

	viper.SetDefault("APP_ENV", "development")

	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", 5432)
	viper.SetDefault("DB_USER", "jje")
	viper.SetDefault("DB_PASSWORD", "jje_secret")
	viper.SetDefault("DB_NAME", "jje_platform")
	viper.SetDefault("DB_SSLMODE", "disable")

	viper.SetDefault("NATS_URL", "nats://localhost:4222")

	viper.SetDefault("JWT_SECRET", DefaultJWTSecret)
	viper.SetDefault("JWT_ISSUER", "jje-platform")
	viper.SetDefault("JWT_EXPIRE_HOURS", 24)

	viper.SetDefault("MINIO_ENDPOINT", "localhost:9000")
	viper.SetDefault("MINIO_ACCESS_KEY", "jje_minio")
	viper.SetDefault("MINIO_SECRET_KEY", "jje_minio_secret")
	viper.SetDefault("MINIO_BUCKET", "jje-scenarios")
	viper.SetDefault("MINIO_USE_SSL", false)
}

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.User, c.Password, c.Host, c.Port, c.DBName, c.SSLMode,
	)
}

type NATSConfig struct {
	URL string
}

type GRPCConfig struct {
	Port int
}

type HTTPConfig struct {
	Port int
}

type JWTConfig struct {
	Secret      string
	Issuer      string
	ExpireHours int
}

// IsProduction reports whether APP_ENV requests production-grade config checks.
func IsProduction() bool {
	return strings.EqualFold(viper.GetString("APP_ENV"), "production")
}

// UsingDefaultJWTSecret reports whether the shipped placeholder secret is still
// in use. Callers should warn in development and refuse to start in production.
func (c JWTConfig) UsingDefaultSecret() bool {
	return c.Secret == DefaultJWTSecret
}

// Validate rejects a JWT config that would produce forgeable tokens.
func (c JWTConfig) Validate() error {
	if c.Secret == "" {
		return fmt.Errorf("JWT_SECRET is empty")
	}
	if IsProduction() && c.UsingDefaultSecret() {
		return fmt.Errorf(
			"JWT_SECRET is still the placeholder %q; generate one with `openssl rand -base64 48` before running with APP_ENV=production",
			DefaultJWTSecret,
		)
	}
	return nil
}

type MinioConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
}

// GetEnv reads from Viper (which includes env vars).
func GetEnv(key, fallback string) string {
	viper.SetDefault(key, fallback)
	return viper.GetString(key)
}

func GetEnvInt(key string, fallback int) int {
	viper.SetDefault(key, fallback)
	return viper.GetInt(key)
}

func GetEnvBool(key string, fallback bool) bool {
	viper.SetDefault(key, fallback)
	return viper.GetBool(key)
}

func LoadDBConfig() DBConfig {
	return DBConfig{
		Host:     viper.GetString("DB_HOST"),
		Port:     viper.GetInt("DB_PORT"),
		User:     viper.GetString("DB_USER"),
		Password: viper.GetString("DB_PASSWORD"),
		DBName:   viper.GetString("DB_NAME"),
		SSLMode:  viper.GetString("DB_SSLMODE"),
	}
}

func LoadNATSConfig() NATSConfig {
	return NATSConfig{
		URL: viper.GetString("NATS_URL"),
	}
}

func LoadJWTConfig() JWTConfig {
	return JWTConfig{
		Secret:      viper.GetString("JWT_SECRET"),
		Issuer:      viper.GetString("JWT_ISSUER"),
		ExpireHours: viper.GetInt("JWT_EXPIRE_HOURS"),
	}
}

type LDAPConfig struct {
	Enabled      bool
	URL          string
	BaseDN       string
	BindDN       string
	BindPassword string
	UserFilter   string
	EmailAttr    string
	NameAttr     string
	UseTLS       bool
}

func LoadLDAPConfig() LDAPConfig {
	return LDAPConfig{
		Enabled:      viper.GetBool("LDAP_ENABLED"),
		URL:          viper.GetString("LDAP_URL"),
		BaseDN:       viper.GetString("LDAP_BASE_DN"),
		BindDN:       viper.GetString("LDAP_BIND_DN"),
		BindPassword: viper.GetString("LDAP_BIND_PASSWORD"),
		UserFilter:   viper.GetString("LDAP_USER_FILTER"),
		EmailAttr:    viper.GetString("LDAP_EMAIL_ATTR"),
		NameAttr:     viper.GetString("LDAP_NAME_ATTR"),
		UseTLS:       viper.GetBool("LDAP_USE_TLS"),
	}
}

func LoadMinioConfig() MinioConfig {
	return MinioConfig{
		Endpoint:  viper.GetString("MINIO_ENDPOINT"),
		AccessKey: viper.GetString("MINIO_ACCESS_KEY"),
		SecretKey: viper.GetString("MINIO_SECRET_KEY"),
		Bucket:    viper.GetString("MINIO_BUCKET"),
		UseSSL:    viper.GetBool("MINIO_USE_SSL"),
	}
}
