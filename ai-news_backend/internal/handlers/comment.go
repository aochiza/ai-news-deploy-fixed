package handlers

import (
    "log"
    "net/http"
    "time"
    
    "github.com/gin-gonic/gin"
    
    "ai-news-backend/internal/database"
    "ai-news-backend/internal/models"
    "ai-news-backend/internal/config"
)

type CommentHandler struct {
    cfg *config.Config
}

func NewCommentHandler(cfg *config.Config) *CommentHandler {
    return &CommentHandler{cfg: cfg}
}

// CreateComment - создание комментария
func (h *CommentHandler) CreateComment(c *gin.Context) {
    log.Println("🔵 [CreateComment] Начало обработки запроса")
    
    postID := c.Param("id")
    log.Printf("🟢 [CreateComment] PostID: %s", postID)
    
    userID, exists := c.Get("userID")
    if !exists {
        log.Println("🔴 [CreateComment] Пользователь не авторизован")
        c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Unauthorized"})
        return
    }
    log.Printf("🟢 [CreateComment] UserID: %v", userID)
    
    var req models.CreateCommentRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        log.Printf("🔴 [CreateComment] Ошибка парсинга JSON: %v", err)
        c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
        return
    }
    
    log.Printf("🟢 [CreateComment] Content: %s", req.Content)
    
    // Проверяем существование поста
    var postExists bool
    err := database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM posts WHERE id = $1)", postID).Scan(&postExists)
    if err != nil {
        log.Printf("🔴 [CreateComment] Ошибка проверки поста: %v", err)
        c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
        return
    }
    
    if !postExists {
        log.Printf("⚠️ [CreateComment] Пост не найден: %s", postID)
        c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Post not found"})
        return
    }
    
    // Получаем username пользователя
    var username string
    err = database.DB.QueryRow("SELECT username FROM users WHERE id = $1", userID).Scan(&username)
    if err != nil {
        log.Printf("⚠️ [CreateComment] Ошибка получения username: %v", err)
        username = "Пользователь"
    }
    
    // Вставляем комментарий (id генерируется автоматически)
    query := `INSERT INTO comments (user_id, post_id, content, created_at) 
              VALUES ($1, $2, $3, $4) 
              RETURNING id, user_id, post_id, content, created_at`
    
    var commentID int
    var commentUserID string
    var commentPostID string
    var commentContent string
    var createdAt time.Time
    
    err = database.DB.QueryRow(query, userID, postID, req.Content, time.Now()).Scan(
        &commentID, &commentUserID, &commentPostID, &commentContent, &createdAt,
    )
    
    if err != nil {
        log.Printf("🔴 [CreateComment] Ошибка вставки в БД: %v", err)
        c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
        return
    }
    
    // Обновляем счетчик комментариев в посте
    _, err = database.DB.Exec("UPDATE posts SET comments_count = comments_count + 1 WHERE id = $1", postID)
    if err != nil {
        log.Printf("⚠️ [CreateComment] Ошибка обновления счетчика комментариев: %v", err)
    }
    
    // Формируем ответ
    response := models.Comment{
        ID:        commentID,
        UserID:    commentUserID,
        PostID:    commentPostID,
        Content:   commentContent,
        CreatedAt: createdAt,
        UpdatedAt: createdAt,
    }
    
    log.Printf("✅ [CreateComment] Комментарий создан: ID=%d", commentID)
    c.JSON(http.StatusCreated, response)
}

// GetComments - получение комментариев к посту
func (h *CommentHandler) GetComments(c *gin.Context) {
    postID := c.Param("id")
    log.Printf("🔵 [GetComments] Запрос комментариев для поста: %s", postID)
    
    query := `
        SELECT c.id, c.user_id, c.content, c.created_at, u.username
        FROM comments c
        JOIN users u ON c.user_id = u.id
        WHERE c.post_id = $1
        ORDER BY c.created_at DESC
    `
    
    rows, err := database.DB.Query(query, postID)
    if err != nil {
        log.Printf("🔴 [GetComments] Ошибка запроса: %v", err)
        c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
        return
    }
    defer rows.Close()
    
    var comments []models.Comment
    for rows.Next() {
        var comment models.Comment
        var username string
        
        err := rows.Scan(&comment.ID, &comment.UserID, &comment.Content, &comment.CreatedAt, &username)
        if err != nil {
            log.Printf("⚠️ [GetComments] Ошибка сканирования: %v", err)
            continue
        }
        
        comments = append(comments, comment)
    }
    
    log.Printf("✅ [GetComments] Найдено %d комментариев", len(comments))
    c.JSON(http.StatusOK, comments)
}

// UpdateComment - обновление комментария
func (h *CommentHandler) UpdateComment(c *gin.Context) {
    commentID := c.Param("id")
    userID, _ := c.Get("userID")
    
    var req models.CreateCommentRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
        return
    }
    
    // Проверяем, принадлежит ли комментарий пользователю
    var ownerID string
    err := database.DB.QueryRow("SELECT user_id FROM comments WHERE id = $1", commentID).Scan(&ownerID)
    if err != nil {
        c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Comment not found"})
        return
    }
    
    if ownerID != userID {
        c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "You can only edit your own comments"})
        return
    }
    
    _, err = database.DB.Exec("UPDATE comments SET content = $1, updated_at = NOW() WHERE id = $2", req.Content, commentID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "Comment updated"})
}

// DeleteComment - удаление комментария
func (h *CommentHandler) DeleteComment(c *gin.Context) {
    commentID := c.Param("id")
    userID, _ := c.Get("userID")
    
    // Получаем post_id перед удалением
    var postID string
    err := database.DB.QueryRow("SELECT post_id FROM comments WHERE id = $1", commentID).Scan(&postID)
    if err != nil {
        c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Comment not found"})
        return
    }
    
    // Проверяем, принадлежит ли комментарий пользователю
    var ownerID string
    err = database.DB.QueryRow("SELECT user_id FROM comments WHERE id = $1", commentID).Scan(&ownerID)
    if err != nil {
        c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Comment not found"})
        return
    }
    
    if ownerID != userID {
        c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "You can only delete your own comments"})
        return
    }
    
    _, err = database.DB.Exec("DELETE FROM comments WHERE id = $1", commentID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: err.Error()})
        return
    }
    
    // Уменьшаем счетчик комментариев в посте
    _, err = database.DB.Exec("UPDATE posts SET comments_count = comments_count - 1 WHERE id = $1", postID)
    if err != nil {
        log.Printf("⚠️ [DeleteComment] Ошибка обновления счетчика комментариев: %v", err)
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "Comment deleted"})
}