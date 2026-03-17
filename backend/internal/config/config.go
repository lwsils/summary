package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Upload   UploadConfig
	OCR      OCRConfig
	AI       AIConfig
}

type ServerConfig struct {
	Port string
	Env  string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

type UploadConfig struct {
	OriginalPath string
	OCRPath      string
	MaxSize      int64 // MB
}

type OCRConfig struct {
	Provider string // "tesseract" or "baidu" or "aliyun"
	APIKey   string
	Secret   string
}

type AIConfig struct {
	Enabled  bool   // AI功能开关
	Provider string // "openai" or "claude" or "chatglm"
	APIKey   string
	Model    string
}

var AppConfig *Config

func Load() {
	// 加载.env文件
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	AppConfig = &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Env:  getEnv("ENV", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "wrong_questions"),
		},
		Upload: UploadConfig{
			OriginalPath: getEnv("UPLOAD_ORIGINAL_PATH", "./uploads/original"),
			OCRPath:      getEnv("UPLOAD_OCR_PATH", "./uploads/ocr"),
			MaxSize:      10, // 10MB
		},
		OCR: OCRConfig{
			Provider: getEnv("OCR_PROVIDER", "tesseract"),
			APIKey:   getEnv("OCR_API_KEY", ""),
			Secret:   getEnv("OCR_SECRET", ""),
		},
		AI: AIConfig{
			Enabled:  getEnv("AI_ENABLED", "false") == "true",
			Provider: getEnv("AI_PROVIDER", "openai"),
			APIKey:   getEnv("AI_API_KEY", ""),
			Model:    getEnv("AI_MODEL", "gpt-4"),
		},
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
