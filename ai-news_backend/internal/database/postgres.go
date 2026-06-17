package database

import (
    "database/sql"
    "fmt"
    "log"
    "time"

    _ "github.com/lib/pq"
    "ai-news-backend/internal/config"
)

var DB *sql.DB

func Connect(cfg *config.Config) error {
    log.Println("🔵 [Database] Начало подключения к PostgreSQL")
    
    connStr := fmt.Sprintf(
        "host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
        cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
    )
    
    log.Printf("🟢 [Database] Строка подключения: host=%s port=%s dbname=%s", 
        cfg.DBHost, cfg.DBPort, cfg.DBName)
    
    var err error
    DB, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Printf("🔴 [Database] Ошибка открытия соединения: %v", err)
        return err
    }
    
    // Настройка пула соединений
    DB.SetMaxOpenConns(25)
    DB.SetMaxIdleConns(5)
    DB.SetConnMaxLifetime(5 * time.Minute)
    
    // Проверка соединения с таймаутом
    log.Println("🟢 [Database] Проверка соединения...")
    if err = DB.Ping(); err != nil {
        log.Printf("🔴 [Database] Ошибка при пинге: %v", err)
        return err
    }
    
    log.Println("✅ [Database] Успешно подключено к PostgreSQL!")
    
    // Проверяем существование таблиц
    err = checkTables()
    if err != nil {
        log.Printf("⚠️ [Database] Проблема с таблицами: %v", err)
    }
    
    return nil
}

func checkTables() error {
    log.Println("🔵 [Database] Проверка существования таблиц...")
    runLegacyTableCheck(DB)
    return nil
}

func Close() error {
    log.Println("🔵 [Database] Закрытие соединения с PostgreSQL")
    if DB != nil {
        err := DB.Close()
        if err != nil {
            log.Printf("🔴 [Database] Ошибка при закрытии: %v", err)
            return err
        }
        log.Println("✅ [Database] Соединение закрыто")
    }
    return nil
}