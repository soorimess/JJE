package config

import (
	"os"
	"testing"

	"github.com/spf13/viper"
)

func TestMain(m *testing.M) {
	viper.AutomaticEnv()
	os.Exit(m.Run())
}

func TestGetEnv(t *testing.T) {
	os.Setenv("TEST_KEY", "test_value")
	defer os.Unsetenv("TEST_KEY")

	if got := GetEnv("TEST_KEY", "fallback"); got != "test_value" {
		t.Errorf("GetEnv() = %q, want %q", got, "test_value")
	}
	if got := GetEnv("MISSING_KEY_XYZ", "fallback"); got != "fallback" {
		t.Errorf("GetEnv() = %q, want %q", got, "fallback")
	}
}

func TestGetEnvInt(t *testing.T) {
	os.Setenv("INT_KEY", "42")
	defer os.Unsetenv("INT_KEY")

	if got := GetEnvInt("INT_KEY", 0); got != 42 {
		t.Errorf("GetEnvInt() = %d, want 42", got)
	}
	if got := GetEnvInt("MISSING_INT_XYZ", 99); got != 99 {
		t.Errorf("GetEnvInt() = %d, want 99", got)
	}
}

func TestGetEnvBool(t *testing.T) {
	os.Setenv("BOOL_KEY", "true")
	defer os.Unsetenv("BOOL_KEY")

	if got := GetEnvBool("BOOL_KEY", false); got != true {
		t.Errorf("GetEnvBool() = %v, want true", got)
	}
	if got := GetEnvBool("MISSING_BOOL_XYZ", true); got != true {
		t.Errorf("GetEnvBool() = %v, want true", got)
	}
}

func TestLoadDBConfig(t *testing.T) {
	os.Setenv("DB_HOST", "myhost")
	os.Setenv("DB_PORT", "5433")
	defer func() {
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
	}()

	cfg := LoadDBConfig()
	if cfg.Host != "myhost" {
		t.Errorf("DB Host = %q, want %q", cfg.Host, "myhost")
	}
	if cfg.Port != 5433 {
		t.Errorf("DB Port = %d, want 5433", cfg.Port)
	}
}

func TestDBConfig_DSN(t *testing.T) {
	cfg := DBConfig{Host: "localhost", Port: 5432, User: "u", Password: "p", DBName: "db", SSLMode: "disable"}
	expected := "postgres://u:p@localhost:5432/db?sslmode=disable"
	if got := cfg.DSN(); got != expected {
		t.Errorf("DSN() = %q, want %q", got, expected)
	}
}
