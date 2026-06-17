package config

import (
    "log"
    "os"
    "strconv"
    "strings"
    "time"

    "github.com/joho/godotenv"
)

type Config struct {
    ServerPort string
    ServerHost string

    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string
    DBSSLMode  string

    JWTSecret      string
    JWTExpireHours time.Duration

    // AllowedOrigins - список разрешённых origin для CORS, разделённых запятой.
    // Например: "http://localhost:5173,https://my-site.com"
    // Если не задано (или "*"), разрешены запросы с любого origin.
    AllowedOrigins []string
}

func Load() *Config {
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found, using environment variables")
    }
    
    expireHours, _ := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))

    rawOrigins := getEnv("CORS_ALLOWED_ORIGINS", "*")
    var allowedOrigins []string
    for _, o := range strings.Split(rawOrigins, ",") {
        o = strings.TrimSpace(o)
        if o != "" {
            allowedOrigins = append(allowedOrigins, o)
        }
    }

    return &Config{
        ServerPort: getEnv("SERVER_PORT", "8080"),
        ServerHost: getEnv("SERVER_HOST", "0.0.0.0"),

        DBHost:     getEnv("DB_HOST", "localhost"),
        DBPort:     getEnv("DB_PORT", "5432"),
        DBUser:     getEnv("DB_USER", "postgres"),
        DBPassword: getEnv("DB_PASSWORD", "postgres123"),
        DBName:     getEnv("DB_NAME", "ai_news_db"),
        DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

        JWTSecret:      getEnv("JWT_SECRET", "your-secret-key"),
        JWTExpireHours: time.Duration(expireHours),

        AllowedOrigins: allowedOrigins,
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}