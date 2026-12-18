package config

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port         string
	LogLevel     slog.Level
	ReadTimeout  time.Duration
	WriteTimeout time.Duration

	DBFin     DBConfig
	DBChamilo DBConfig

	JWTSecret string
	JWTExpiry time.Duration

	RateLimitRPS int

	BaseURL string

	PayPalClientID string
	PayPalSecret   string
	PayPalMode     string

	CaptchaSecret  string
	CaptchaURL     string
	CaptchaProject string
	CaptchaAPIKey  string
	CaptchaSiteKey string
	CaptchaMinScore float64

	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string

	AllowedOrigins []string

	FileUploadPath string
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

func Load() *Config {
	jwtSecret := getEnv("JWT_SECRET", "")
	if jwtSecret == "" {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err == nil {
			jwtSecret = hex.EncodeToString(buf)
		}
	}

	cfg := &Config{
		Port:        getEnv("PORT", "8080"),
		LogLevel:    parseLogLevel(getEnv("LOG_LEVEL", "info")),
		ReadTimeout:  time.Duration(getEnvInt("READ_TIMEOUT_SECONDS", 15)) * time.Second,
		WriteTimeout: time.Duration(getEnvInt("WRITE_TIMEOUT_SECONDS", 15)) * time.Second,

		DBFin: DBConfig{
			Host:     getEnv("DB_FIN_HOST", "finai-db"),
			Port:     getEnv("DB_FIN_PORT", "3306"),
			User:     getEnv("DB_FIN_USER", "root"),
			Password: getEnv("DB_FIN_PASSWORD", ""),
			DBName:   getEnv("DB_FIN_NAME", "fin"),
		},
		DBChamilo: DBConfig{
			Host:     getEnv("DB_CHAMILO_HOST", "finai-db"),
			Port:     getEnv("DB_CHAMILO_PORT", "3306"),
			User:     getEnv("DB_CHAMILO_USER", "root"),
			Password: getEnv("DB_CHAMILO_PASSWORD", ""),
			DBName:   getEnv("DB_CHAMILO_NAME", "fondoint_chamilo"),
		},

		JWTSecret: jwtSecret,
		JWTExpiry: 10 * time.Hour,

		RateLimitRPS: getEnvInt("RATE_LIMIT_RPS", 30),

		BaseURL: getEnv("BASE_URL", "http://localhost:4200"),

		PayPalClientID: getEnv("PAYPAL_CLIENT_ID", ""),
		PayPalSecret:   getEnv("PAYPAL_SECRET", ""),
		PayPalMode:     getEnv("PAYPAL_MODE", "sandbox"),

		CaptchaSecret:   getEnv("CAPTCHA_SECRET", ""),
		CaptchaURL:      "https://www.google.com/recaptcha/api/siteverify",
		CaptchaProject:  getEnv("CAPTCHA_PROJECT_ID", ""),
		CaptchaAPIKey:   getEnv("CAPTCHA_API_KEY", ""),
		CaptchaSiteKey:  getEnv("CAPTCHA_SITE_KEY", ""),
		CaptchaMinScore: getEnvFloat("CAPTCHA_MIN_SCORE", 0.5),

		SMTPHost:     getEnv("SMTP_HOST", "mail.fondointeractivodenegocios.com"),
		SMTPPort:     getEnvInt("SMTP_PORT", 581),
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", ""),

		AllowedOrigins: []string{
			"http://localhost:4200",
			"http://localhost",
			"http://frontend",
			"https://fondointeractivodenegocios.com",
			"https://backend.finplusca.local",
		},

		FileUploadPath: getEnv("FILE_UPLOAD_PATH", "/var/www/files"),
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if val := os.Getenv(key); val != "" {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
	}
	return fallback
}

func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
