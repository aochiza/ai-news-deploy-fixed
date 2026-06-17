-- Добавляем интересы пользователей
ALTER TABLE users ADD COLUMN IF NOT EXISTS interests TEXT[] DEFAULT '{}';
ALTER TABLE users ADD COLUMN IF NOT EXISTS avatar_url TEXT;

-- Индекс для быстрого поиска по интересам
CREATE INDEX IF NOT EXISTS idx_users_interests ON users USING GIN(interests);