-- Добавляем просмотры
ALTER TABLE posts ADD COLUMN IF NOT EXISTS views_count INTEGER DEFAULT 0;

-- Индекс для популярных новостей
CREATE INDEX IF NOT EXISTS idx_posts_views ON posts(views_count DESC);
CREATE INDEX IF NOT EXISTS idx_posts_likes ON posts(likes_count DESC);