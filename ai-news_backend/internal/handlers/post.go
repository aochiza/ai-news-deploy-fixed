package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ai-news-backend/internal/config"
	"ai-news-backend/internal/database"
	"ai-news-backend/internal/models"
)

type PostHandler struct {
	cfg *config.Config
}

func NewPostHandler(cfg *config.Config) *PostHandler {
	return &PostHandler{cfg: cfg}
}

// GetPosts - лента новостей с сортировкой по популярности
func (h *PostHandler) GetPosts(c *gin.Context) {
	log.Println("🔵 [GetPosts] Начало обработки запроса")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	sort := c.DefaultQuery("sort", "popular")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	var orderBy string
	if sort == "recent" {
		orderBy = "created_at DESC"
	} else {
		orderBy = "(COALESCE(likes_count, 0) * 3 + COALESCE(views_count, 0) + COALESCE(comments_count, 0) * 2) DESC, created_at DESC"
	}

	log.Printf("🟢 [GetPosts] Параметры: page=%d, limit=%d, sort=%s, offset=%d", page, limit, sort, offset)

	query := `
        SELECT id, title, content, image_url, category, 
               COALESCE(likes_count, 0) as likes_count, 
               COALESCE(comments_count, 0) as comments_count,
               COALESCE(views_count, 0) as views_count,
               created_at
        FROM posts
        ORDER BY ` + orderBy + `
        LIMIT $1 OFFSET $2`

	log.Printf("🟢 [GetPosts] Выполняем запрос: %s", query)

	rows, err := database.DB.Query(query, limit, offset)
	if err != nil {
		log.Printf("🔴 [GetPosts] Ошибка запроса: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.ImageURL,
			&post.Category, &post.LikesCount, &post.CommentsCount, &post.ViewsCount, &post.CreatedAt)
		if err != nil {
			log.Printf("⚠️ [GetPosts] Ошибка сканирования строки: %v", err)
			continue
		}
		posts = append(posts, post)
	}

	var totalCount int
	err = database.DB.QueryRow("SELECT COUNT(*) FROM posts").Scan(&totalCount)
	if err != nil {
		log.Printf("⚠️ [GetPosts] Ошибка подсчета записей: %v", err)
		totalCount = 0
	}

	log.Printf("✅ [GetPosts] Успешно загружено %d из %d постов", len(posts), totalCount)
	c.JSON(http.StatusOK, models.PostListResponse{
		Posts:      posts,
		TotalCount: totalCount,
		Page:       page,
		Limit:      limit,
	})
}

// GetTrendingPosts - популярные за последние 24 часа
// GetTrendingPosts - популярные посты (топ по лайкам и просмотрам)
func (h *PostHandler) GetTrendingPosts(c *gin.Context) {
	log.Println("🔵 [GetTrendingPosts] Начало обработки запроса")

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if limit > 50 {
		limit = 50
	}

	log.Printf("🟢 [GetTrendingPosts] Лимит: %d", limit)

	// Убираем фильтр по дате "WHERE created_at > NOW() - INTERVAL '24 hours'"
	query := `
        SELECT id, title, content, image_url, category, 
               COALESCE(likes_count, 0) as likes_count,
               COALESCE(views_count, 0) as views_count,
               COALESCE(comments_count, 0) as comments_count,
               created_at
        FROM posts
        ORDER BY (COALESCE(likes_count, 0) * 3 + COALESCE(views_count, 0) + COALESCE(comments_count, 0) * 2) DESC
        LIMIT $1
    `

	rows, err := database.DB.Query(query, limit)
	if err != nil {
		log.Printf("🔴 [GetTrendingPosts] Ошибка запроса: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.ImageURL,
			&post.Category, &post.LikesCount, &post.ViewsCount, &post.CommentsCount, &post.CreatedAt)
		if err != nil {
			log.Printf("⚠️ [GetTrendingPosts] Ошибка сканирования: %v", err)
			continue
		}
		posts = append(posts, post)
	}

	log.Printf("✅ [GetTrendingPosts] Найдено %d популярных постов", len(posts))
	c.JSON(http.StatusOK, posts)
}

// GetRecommendedPosts - рекомендации по интересам
func (h *PostHandler) GetRecommendedPosts(c *gin.Context) {
	log.Println("🔵 [GetRecommendedPosts] Начало обработки запроса")

	userID, exists := c.Get("userID")
	if !exists {
		log.Println("⚠️ [GetRecommendedPosts] Пользователь не авторизован")
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Unauthorized"})
		return
	}

	log.Printf("🟢 [GetRecommendedPosts] UserID: %v", userID)

	// Получаем интересы пользователя как строку и парсим
	var interestsStr string
	err := database.DB.QueryRow("SELECT interests FROM users WHERE id = $1", userID).Scan(&interestsStr)
	if err != nil {
		log.Printf("⚠️ [GetRecommendedPosts] Ошибка получения интересов: %v", err)
		c.JSON(http.StatusOK, []models.Post{})
		return
	}

	// Преобразуем строку в массив (формат: {tech,sports} или ["tech","sports"])
	var interests []string
	if interestsStr != "" && interestsStr != "{}" {
		// Убираем фигурные скобки и разбиваем по запятой
		cleaned := interestsStr[1 : len(interestsStr)-1]
		if cleaned != "" {
			interests = strings.Split(cleaned, ",")
		}
	}

	if len(interests) == 0 {
		log.Println("⚠️ [GetRecommendedPosts] У пользователя нет интересов")
		c.JSON(http.StatusOK, []models.Post{})
		return
	}

	log.Printf("🟢 [GetRecommendedPosts] Интересы пользователя: %v", interests)

	// Строим IN запрос
	placeholders := ""
	args := []interface{}{}
	for i, interest := range interests {
		if i > 0 {
			placeholders += ","
		}
		placeholders += "$" + strconv.Itoa(i+1)
		args = append(args, interest)
	}

	query := `
        SELECT id, title, content, image_url, category, 
               COALESCE(likes_count, 0) as likes_count,
               COALESCE(views_count, 0) as views_count,
               COALESCE(comments_count, 0) as comments_count,
               created_at
        FROM posts
        WHERE category IN (` + placeholders + `)
        ORDER BY created_at DESC
        LIMIT 20
    `

	log.Printf("🟢 [GetRecommendedPosts] Выполняем запрос с категориями: %v", interests)

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		log.Printf("🔴 [GetRecommendedPosts] Ошибка запроса: %v", err)
		c.JSON(http.StatusOK, []models.Post{})
		return
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.ImageURL,
			&post.Category, &post.LikesCount, &post.ViewsCount, &post.CommentsCount, &post.CreatedAt)
		if err != nil {
			log.Printf("⚠️ [GetRecommendedPosts] Ошибка сканирования: %v", err)
			continue
		}
		posts = append(posts, post)
	}

	log.Printf("[GetRecommendedPosts] Найдено %d рекомендаций", len(posts))
	c.JSON(http.StatusOK, posts)
}

// GetPostByID - получение поста с увеличением просмотров
func (h *PostHandler) GetPostByID(c *gin.Context) {
	postID := c.Param("id")
	log.Printf("🔵 [GetPostByID] Запрос поста ID: %s", postID)

	// Обновляем просмотры ДО получения поста
	_, err := database.DB.Exec("UPDATE posts SET views_count = views_count + 1 WHERE id = $1", postID)
	if err != nil {
		log.Printf("⚠️ [GetPostByID] Ошибка обновления просмотров: %v", err)
	} else {
		log.Printf("🟢 [GetPostByID] Увеличен счетчик просмотров для поста %s", postID)
	}

	// Получаем обновленный пост
	var post models.Post
	query := `SELECT id, title, content, image_url, category, 
                     COALESCE(likes_count, 0), COALESCE(comments_count, 0),
                     COALESCE(views_count, 0), created_at
              FROM posts WHERE id = $1`

	err = database.DB.QueryRow(query, postID).Scan(
		&post.ID, &post.Title, &post.Content, &post.ImageURL,
		&post.Category, &post.LikesCount, &post.CommentsCount, &post.ViewsCount, &post.CreatedAt)

	if err == sql.ErrNoRows {
		log.Printf("⚠️ [GetPostByID] Пост не найден: %s", postID)
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Post not found"})
		return
	}
	if err != nil {
		log.Printf("🔴 [GetPostByID] Ошибка запроса: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, post)
}

// SavePost - сохранение новости
func (h *PostHandler) SavePost(c *gin.Context) {
	log.Println("🔵 [SavePost] Начало обработки запроса")

	var req models.SavePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("🔴 [SavePost] Ошибка парсинга JSON: %v", err)
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	log.Printf("🟢 [SavePost] Получены данные: Title=%s, Category=%s, ContentLen=%d",
		req.Title, req.Category, len(req.Content))

	// Проверяем соединение с БД
	if database.DB == nil {
		log.Println("🔴 [SavePost] Нет соединения с базой данных!")
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Database not connected"})
		return
	}

	// Проверяем, существует ли таблица posts
	var tableExists bool
	err := database.DB.QueryRow("SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'posts')").Scan(&tableExists)
	if err != nil {
		log.Printf("🔴 [SavePost] Ошибка проверки таблицы: %v", err)
	} else if !tableExists {
		log.Println("🔴 [SavePost] Таблица 'posts' не существует!")
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Table 'posts' does not exist"})
		return
	}

	var post models.Post
	query := `INSERT INTO posts (id, title, content, image_url, category, likes_count, comments_count, views_count, created_at) 
              VALUES ($1, $2, $3, $4, $5, 0, 0, 0, $6) 
              RETURNING id, title, content, image_url, category, likes_count, comments_count, views_count, created_at`

	// Генерируем ID и время
	postID := generateID(req.Title)
	createdAt := time.Now()

	log.Printf("🟢 [SavePost] Генерируем ID: %s", postID)

	err = database.DB.QueryRow(query, postID, req.Title, req.Content, req.ImageURL, req.Category, createdAt).
		Scan(&post.ID, &post.Title, &post.Content, &post.ImageURL, &post.Category,
			&post.LikesCount, &post.CommentsCount, &post.ViewsCount, &post.CreatedAt)

	if err != nil {
		log.Printf("🔴 [SavePost] Ошибка вставки в БД: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	log.Printf("✅ [SavePost] Новость успешно сохранена: ID=%s, Title=%s", post.ID, post.Title)
	c.JSON(http.StatusCreated, post)
}

// LikePost - лайк/дизлайк
func (h *PostHandler) LikePost(c *gin.Context) {
	userID, _ := c.Get("userID")
	postID := c.Param("id")

	log.Printf("🔵 [LikePost] UserID=%v, PostID=%s", userID, postID)

	// Проверяем существование поста
	var postExists bool
	err := database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM posts WHERE id = $1)", postID).Scan(&postExists)
	if err != nil {
		log.Printf("🔴 [LikePost] Ошибка проверки поста: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	if !postExists {
		log.Printf("⚠️ [LikePost] Пост не найден: %s", postID)
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Post not found"})
		return
	}

	// Проверяем, есть ли лайк
	var alreadyLiked bool
	err = database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM likes WHERE user_id = $1 AND post_id = $2)", userID, postID).Scan(&alreadyLiked)
	if err != nil {
		log.Printf("🔴 [LikePost] Ошибка проверки лайка: %v", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
		return
	}

	log.Printf("🟢 [LikePost] Уже лайкнуто: %v", alreadyLiked)

	if alreadyLiked {
		_, err = database.DB.Exec("DELETE FROM likes WHERE user_id = $1 AND post_id = $2", userID, postID)
		if err != nil {
			log.Printf("🔴 [LikePost] Ошибка удаления лайка: %v", err)
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		_, err = database.DB.Exec("UPDATE posts SET likes_count = likes_count - 1 WHERE id = $1", postID)
		if err != nil {
			log.Printf("🔴 [LikePost] Ошибка обновления счетчика лайков: %v", err)
		}
		log.Printf("✅ [LikePost] Лайк удален для поста %s", postID)
	} else {
		_, err = database.DB.Exec("INSERT INTO likes (user_id, post_id) VALUES ($1, $2)", userID, postID)
		if err != nil {
			log.Printf("🔴 [LikePost] Ошибка добавления лайка: %v", err)
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
			return
		}

		_, err = database.DB.Exec("UPDATE posts SET likes_count = likes_count + 1 WHERE id = $1", postID)
		if err != nil {
			log.Printf("🔴 [LikePost] Ошибка обновления счетчика лайков: %v", err)
		}
		log.Printf("✅ [LikePost] Лайк добавлен для поста %s", postID)
	}

	var likesCount int
	err = database.DB.QueryRow("SELECT likes_count FROM posts WHERE id = $1", postID).Scan(&likesCount)
	if err != nil {
		log.Printf("⚠️ [LikePost] Ошибка получения счетчика лайков: %v", err)
		likesCount = 0
	}

	log.Printf("✅ [LikePost] Новое количество лайков: %d", likesCount)
	c.JSON(http.StatusOK, gin.H{
		"liked":       !alreadyLiked,
		"likes_count": likesCount,
	})
}

// GetLikedPosts - посты, которые лайкнул пользователь
func (h *PostHandler) GetLikedPosts(c *gin.Context) {
	userID, _ := c.Get("userID")
	log.Printf("🔵 [GetLikedPosts] UserID=%v", userID)

	rows, err := database.DB.Query("SELECT post_id FROM likes WHERE user_id = $1", userID)
	if err != nil {
		log.Printf("🔴 [GetLikedPosts] Ошибка запроса: %v", err)
		c.JSON(http.StatusOK, []string{})
		return
	}
	defer rows.Close()

	var likedIDs []string
	for rows.Next() {
		var id string
		err := rows.Scan(&id)
		if err != nil {
			log.Printf("⚠️ [GetLikedPosts] Ошибка сканирования: %v", err)
			continue
		}
		likedIDs = append(likedIDs, id)
	}

	log.Printf("✅ [GetLikedPosts] Найдено %d лайкнутых постов", len(likedIDs))
	c.JSON(http.StatusOK, gin.H{"liked_post_ids": likedIDs})
}

// Вспомогательная функция для генерации ID
func generateID(title string) string {
	// Используем UUID вместо строки
	return uuid.New().String()
}
