package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	Business BusinessConfig
	Payment  PaymentConfig
	Midtrans MidtransConfig
}

type MidtransConfig struct {
	ServerKey    string
	ClientKey    string
	IsProduction bool
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type PaymentConfig struct {
	WebhookSecret string
}

type ServerConfig struct {
	Env     string
	Port    string
	AppName string
	AppURL  string
}

type DatabaseConfig struct {
	Host                  string
	Port                  string
	User                  string
	Password              string
	Name                  string
	SSLMode               string
	TimeZone              string
	MaxOpenConns          int
	MaxIdleConns          int
	ConnMaxLifetimeMin    int
	ConnMaxIdleTimeMin    int
}

type JWTConfig struct {
	Secret                 string
	ExpirationHours        int
	RefreshTokenExpDays    int
}

type BusinessConfig struct {
	RegistrationDPAmount      float64
	SavingsAllocation         float64
	BaseMerchandiseAllocation float64
	RewardPoolAllocation      float64
	SponsorCommissionG1       float64
	UplineCommissionG2        float64
	UplineCommissionG3        float64
	UplineCommissionG4        float64
	UplineCommissionG5        float64
	UplineUpgradeIncrement    float64
}

// LoadConfig loads environment variables from .env file or system environment
func LoadConfig(envPath ...string) (*Config, error) {
	if len(envPath) > 0 {
		_ = godotenv.Load(envPath[0])
	} else {
		_ = godotenv.Load()
	}

	cfg := &Config{
		Server: ServerConfig{
			Env:     getEnv("SERVER_ENV", "development"),
			Port:    getEnv("SERVER_PORT", "8080"),
			AppName: getEnv("APP_NAME", "Anidar Travel API"),
			AppURL:  getEnv("APP_URL", "http://localhost:8080"),
		},
		Database: DatabaseConfig{
			Host:               getEnv("DB_HOST", "127.0.0.1"),
			Port:               getEnv("DB_PORT", "5433"),
			User:               getEnv("DB_USER", "postgres"),
			Password:           getEnv("DB_PASSWORD", "postgres"),
			Name:               getEnv("DB_NAME", "anidar_travel_db"),
			SSLMode:            getEnv("DB_SSLMODE", "disable"),
			TimeZone:           getEnv("DB_TIMEZONE", "Asia/Jakarta"),
			MaxOpenConns:       getEnvInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:       getEnvInt("DB_MAX_IDLE_CONNS", 10),
			ConnMaxLifetimeMin: getEnvInt("DB_CONN_MAX_LIFETIME_MINUTES", 30),
			ConnMaxIdleTimeMin: getEnvInt("DB_CONN_MAX_IDLE_TIME_MINUTES", 5),
		},
		JWT: JWTConfig{
			Secret:              getEnv("JWT_SECRET", "super-secret-jwt-key-anidar-travel-syariah-2026-min-32-chars"),
			ExpirationHours:     getEnvInt("JWT_EXPIRATION_HOURS", 24),
			RefreshTokenExpDays: getEnvInt("REFRESH_TOKEN_EXPIRATION_DAYS", 7),
		},
		Business: BusinessConfig{
			RegistrationDPAmount:      getEnvFloat("REGISTRATION_DP_AMOUNT", 1000000),
			SavingsAllocation:         getEnvFloat("SAVINGS_ALLOCATION", 100000),
			BaseMerchandiseAllocation: getEnvFloat("BASE_MERCHANDISE_ALLOCATION", 350000),
			RewardPoolAllocation:      getEnvFloat("REWARD_POOL_ALLOCATION", 50000),
			SponsorCommissionG1:       getEnvFloat("SPONSOR_COMMISSION_G1", 250000),
			UplineCommissionG2:        getEnvFloat("UPLINE_COMMISSION_G2", 100000),
			UplineCommissionG3:        getEnvFloat("UPLINE_COMMISSION_G3", 50000),
			UplineCommissionG4:        getEnvFloat("UPLINE_COMMISSION_G4", 50000),
			UplineCommissionG5:        getEnvFloat("UPLINE_COMMISSION_G5", 50000),
			UplineUpgradeIncrement:    getEnvFloat("UPLINE_UPGRADE_INCREMENT", 50000),
		},
		Payment: PaymentConfig{
			WebhookSecret: getEnv("PAYMENT_WEBHOOK_SECRET", "anidar-payment-webhook-secret-key-2026-sha512"),
		},
		Midtrans: MidtransConfig{
			ServerKey:    getEnv("MIDTRANS_SERVER_KEY", ""),
			ClientKey:    getEnv("MIDTRANS_CLIENT_KEY", ""),
			IsProduction: getEnvBool("MIDTRANS_IS_PRODUCTION", false),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "127.0.0.1:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
	}

	log.Printf("[CONFIG] Successfully loaded configuration for environment: %s", cfg.Server.Env)
	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	if val, exists := os.LookupEnv(key); exists && val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val, exists := os.LookupEnv(key); exists && val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			return intVal
		}
	}
	return defaultVal
}

func getEnvFloat(key string, defaultVal float64) float64 {
	if val, exists := os.LookupEnv(key); exists && val != "" {
		if floatVal, err := strconv.ParseFloat(val, 64); err == nil {
			return floatVal
		}
	}
	return defaultVal
}

func getEnvBool(key string, defaultVal bool) bool {
	if val, exists := os.LookupEnv(key); exists && val != "" {
		if boolVal, err := strconv.ParseBool(val); err == nil {
			return boolVal
		}
	}
	return defaultVal
}
