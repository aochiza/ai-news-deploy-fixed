package database

import (
    "database/sql"
    "fmt"
    "log"
    "os"
    "path/filepath"
    "sort"
)

// RunMigrations применяет все .sql файлы из directory, которые ещё не были
// применены. Список применённых миграций хранится в таблице schema_migrations.
//
// Это сделано независимым от механизма docker-entrypoint-initdb.d, который
// срабатывает ТОЛЬКО при первой инициализации пустого volume Postgres.
// Если volume уже существовал (например, контейнер поднимали раньше или
// деплоили повторно), init-скрипты Postgres не запускаются повторно, и
// миграции тихо пропускаются. Явный раннер в коде backend'а гарантирует,
// что схема БД всегда соответствует ожидаемой при каждом старте сервера.
func RunMigrations(directory string) error {
    log.Println("🔵 [Migrate] Проверка миграций...")

    if err := ensureMigrationsTable(); err != nil {
        return fmt.Errorf("failed to create schema_migrations table: %w", err)
    }

    files, err := os.ReadDir(directory)
    if err != nil {
        if os.IsNotExist(err) {
            log.Printf("⚠️ [Migrate] Папка %s не найдена, миграции пропущены", directory)
            return nil
        }
        return fmt.Errorf("failed to read migrations directory: %w", err)
    }

    var sqlFiles []string
    for _, f := range files {
        if !f.IsDir() && filepath.Ext(f.Name()) == ".sql" {
            sqlFiles = append(sqlFiles, f.Name())
        }
    }
    sort.Strings(sqlFiles)

    if len(sqlFiles) == 0 {
        log.Println("⚠️ [Migrate] SQL-файлы не найдены")
        return nil
    }

    applied, err := getAppliedMigrations()
    if err != nil {
        return fmt.Errorf("failed to load applied migrations: %w", err)
    }

    appliedCount := 0
    for _, name := range sqlFiles {
        if applied[name] {
            continue
        }

        path := filepath.Join(directory, name)
        content, err := os.ReadFile(path)
        if err != nil {
            return fmt.Errorf("failed to read migration %s: %w", name, err)
        }

        log.Printf("🟢 [Migrate] Применяю %s...", name)

        tx, err := DB.Begin()
        if err != nil {
            return fmt.Errorf("failed to begin transaction for %s: %w", name, err)
        }

        if _, err := tx.Exec(string(content)); err != nil {
            tx.Rollback()
            return fmt.Errorf("failed to apply migration %s: %w", name, err)
        }

        if _, err := tx.Exec(
            "INSERT INTO schema_migrations (filename) VALUES ($1)", name,
        ); err != nil {
            tx.Rollback()
            return fmt.Errorf("failed to record migration %s: %w", name, err)
        }

        if err := tx.Commit(); err != nil {
            return fmt.Errorf("failed to commit migration %s: %w", name, err)
        }

        log.Printf("✅ [Migrate] %s применена", name)
        appliedCount++
    }

    if appliedCount == 0 {
        log.Println("✅ [Migrate] Все миграции уже применены, изменений нет")
    } else {
        log.Printf("✅ [Migrate] Применено новых миграций: %d", appliedCount)
    }

    return nil
}

func ensureMigrationsTable() error {
    _, err := DB.Exec(`
        CREATE TABLE IF NOT EXISTS schema_migrations (
            filename TEXT PRIMARY KEY,
            applied_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
        )
    `)
    return err
}

func getAppliedMigrations() (map[string]bool, error) {
    rows, err := DB.Query("SELECT filename FROM schema_migrations")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    applied := make(map[string]bool)
    for rows.Next() {
        var name string
        if err := rows.Scan(&name); err != nil {
            return nil, err
        }
        applied[name] = true
    }
    return applied, rows.Err()
}

// runLegacyTableCheck сохранена для совместимости с прежним поведением:
// логирует, какие из основных таблиц присутствуют в БД. Не блокирует запуск.
func runLegacyTableCheck(db *sql.DB) {
    tables := []string{"users", "posts", "likes", "comments"}
    for _, table := range tables {
        var exists bool
        query := "SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = $1)"
        if err := db.QueryRow(query, table).Scan(&exists); err != nil {
            log.Printf("⚠️ [Database] Ошибка проверки таблицы %s: %v", table, err)
            continue
        }
        if exists {
            log.Printf("✅ [Database] Таблица '%s' существует", table)
        } else {
            log.Printf("⚠️ [Database] Таблица '%s' не существует!", table)
        }
    }
}
