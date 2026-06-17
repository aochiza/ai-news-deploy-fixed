package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
	"database/sql"

    "ai-news-backend/internal/database"
    "ai-news-backend/internal/models"
    "ai-news-backend/internal/config"
)

type UserHandler struct {
    cfg *config.Config
}

func NewUserHandler(cfg *config.Config) *UserHandler {
    return &UserHandler{cfg: cfg}
}

// GetProfile - получить профиль пользователя
func (h *UserHandler) GetProfile(c *gin.Context) {
    userID, _ := c.Get("userID")

    var user models.User
    var avatarURL sql.NullString
    var interests []string

    err := database.DB.QueryRow(`
        SELECT id, username, email, avatar_url, COALESCE(interests, '{}'), created_at, updated_at
        FROM users WHERE id = $1
    `, userID).Scan(&user.ID, &user.Username, &user.Email, &avatarURL, &interests, &user.CreatedAt, &user.UpdatedAt)

    if err != nil {
        c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "User not found"})
        return
    }

    if avatarURL.Valid {
        user.AvatarURL = &avatarURL.String
    }
    user.Interests = interests

    c.JSON(http.StatusOK, user)
}

// UpdateProfile - обновление профиля
func (h *UserHandler) UpdateProfile(c *gin.Context) {
    userID, _ := c.Get("userID")

    var req models.UpdateProfileRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
        return
    }

    // Обновляем
    _, err := database.DB.Exec(`
        UPDATE users SET 
            username = COALESCE($1, username),
            interests = COALESCE($2, interests),
            updated_at = NOW()
        WHERE id = $3
    `, req.Username, req.Interests, userID)

    if err != nil {
        c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to update profile"})
        return
    }

    // Возвращаем обновлённого пользователя
    var user models.User
    var avatarURL sql.NullString
    var interests []string
    database.DB.QueryRow(`
        SELECT id, username, email, avatar_url, COALESCE(interests, '{}'), created_at, updated_at
        FROM users WHERE id = $1
    `, userID).Scan(&user.ID, &user.Username, &user.Email, &avatarURL, &interests, &user.CreatedAt, &user.UpdatedAt)

    if avatarURL.Valid {
        user.AvatarURL = &avatarURL.String
    }
    user.Interests = interests

    c.JSON(http.StatusOK, user)
}

// ChangePassword - смена пароля
func (h *UserHandler) ChangePassword(c *gin.Context) {
    userID, _ := c.Get("userID")

    var req models.ChangePasswordRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
        return
    }

    // Получаем старый хеш
    var currentHash string
    database.DB.QueryRow("SELECT password_hash FROM users WHERE id = $1", userID).Scan(&currentHash)

    // Проверяем старый пароль
    if err := bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(req.OldPassword)); err != nil {
        c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Invalid current password"})
        return
    }

    // Хешируем новый
    newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
    if err != nil {
        c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to hash password"})
        return
    }

    // Сохраняем
    _, err = database.DB.Exec("UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2", newHash, userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to update password"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
}