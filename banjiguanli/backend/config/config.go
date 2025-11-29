package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DBPath        string
	JWTSecret     string
	JWTExpiration time.Duration
}

var AppConfig *Config

func LoadConfig() error {
	// 加载 .env 文件
	_ = godotenv.Load()

	// 设置默认值
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./banjiguanli.db"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default_secret_key" // 生产环境应该使用环境变量设置
	}

	jwtExpiration := os.Getenv("JWT_EXPIRATION")
	if jwtExpiration == "" {
		jwtExpiration = "24h"
	}

	expiration, err := time.ParseDuration(jwtExpiration)
	if err != nil {
		expiration = 24 * time.Hour
	}

	AppConfig = &Config{
		Port:          port,
		DBPath:        dbPath,
		JWTSecret:     jwtSecret,
		JWTExpiration: expiration,
	}

	return nil
}