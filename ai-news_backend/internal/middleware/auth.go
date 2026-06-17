package middleware

import (
    "strings"
    "net/http"
    
    "github.com/gin-gonic/gin"
    
    "ai-news-backend/internal/config"
    "ai-news-backend/internal/utils"
    "ai-news-backend/internal/models"
)

func AuthMiddleware(cfg *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Missing authorization header"})
            c.Abort()
            return
        }
        
        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Invalid authorization format"})
            c.Abort()
            return
        }
        
        claims, err := utils.ValidateToken(parts[1], cfg)
        if err != nil {
            c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "Invalid or expired token"})
            c.Abort()
            return
        }
        
        c.Set("userID", claims.UserID)
        c.Set("username", claims.Username)
        c.Set("email", claims.Email)
        
        c.Next()
    }
}