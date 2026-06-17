package handlers

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"

	"ai-news-backend/internal/config"
	"ai-news-backend/internal/database"
	"ai-news-backend/internal/models"
	"ai-news-backend/internal/utils"
)

type AuthHandler struct {
	cfg *config.Config
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{cfg: cfg}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to hash password"})
		return
	}

	var interests interface{}
	if req.Interests != nil && len(req.Interests) > 0 {
		interests = pq.Array(req.Interests)
	} else {
		interests = pq.Array([]string{})
	}

	query := `INSERT INTO users (username, email, password_hash, interests) 
              VALUES ($1, $2, $3, $4) 
              RETURNING id, username, email, created_at, updated_at`

	var user models.User
	err = database.DB.QueryRow(query, req.Username, req.Email, string(hashedPassword), interests).
		Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		log.Println("Insert error:", err)
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Insert failed: " + err.Error()})
		return
	}

	user.Interests = req.Interests
	if user.Interests == nil {
		user.Interests = []string{}
	}

	token, err := utils.GenerateToken(user.ID, user.Username, user.Email, h.cfg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to generate token"})
		return
	}

	c.JSON(http.StatusCreated, models.LoginResponse{
		Token: token,
		User:  &user,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: err.Error()})
		return
	}

	var user models.User
	var passwordHash string
	var avatarURL sql.NullString
	var interests []string

	query := `SELECT id, username, email, password_hash, avatar_url, COALESCE(interests, '{}'), created_at, updated_at 
              FROM users WHERE email = $1`

	// ✅ Используем pq.Array для сканирования массива
	err := database.DB.QueryRow(query, req.Email).
		Scan(&user.ID, &user.Username, &user.Email, &passwordHash, &avatarURL, pq.Array(&interests), &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Invalid email or password"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Database error: " + err.Error()})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Invalid email or password"})
		return
	}

	if avatarURL.Valid {
		user.AvatarURL = &avatarURL.String
	}
	user.Interests = interests

	token, err := utils.GenerateToken(user.ID, user.Username, user.Email, h.cfg)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, models.LoginResponse{
		Token: token,
		User:  &user,
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Unauthorized"})
		return
	}

	var user models.User
	var avatarURL sql.NullString
	var interests []string

	query := `SELECT id, username, email, avatar_url, COALESCE(interests, '{}'), created_at, updated_at 
              FROM users WHERE id = $1`

	err := database.DB.QueryRow(query, userID).
		Scan(&user.ID, &user.Username, &user.Email, &avatarURL, pq.Array(&interests), &user.CreatedAt, &user.UpdatedAt)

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
