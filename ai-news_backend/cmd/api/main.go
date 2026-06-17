package main

import (
    "log"

    "github.com/gin-gonic/gin"

    "ai-news-backend/internal/config"
    "ai-news-backend/internal/database"
    "ai-news-backend/internal/handlers"
    "ai-news-backend/internal/middleware"
)

func isOriginAllowed(origin string, allowed []string) bool {
    for _, o := range allowed {
        if o == "*" || o == origin {
            return true
        }
    }
    return false
}

func main() {
    cfg := config.Load()

    if err := database.Connect(cfg); err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    defer database.Close()

    // Применяем миграции явно, не надеясь на docker-entrypoint-initdb.d
    // (тот срабатывает только при первой инициализации пустого volume Postgres).
    if err := database.RunMigrations("./migrations"); err != nil {
        log.Fatal("Failed to run migrations:", err)
    }

    router := gin.Default()

    // CORS middleware - должен быть ПЕРВЫМ
    router.Use(func(c *gin.Context) {
        origin := c.Request.Header.Get("Origin")

        if isOriginAllowed(origin, cfg.AllowedOrigins) {
            // Если разрешено "*" — отражаем origin запроса (а не шлём литеральную звёздочку),
            // чтобы Access-Control-Allow-Credentials работал корректно во всех браузерах.
            if origin != "" {
                c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
            } else {
                c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
            }
            c.Writer.Header().Set("Vary", "Origin")
        }

        c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
        c.Writer.Header().Set("Access-Control-Max-Age", "86400")

        // Обрабатываем OPTIONS запросы
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }

        c.Next()
    })

    // Добавляем middleware для логирования запросов
    router.Use(gin.Logger())
    router.Use(gin.Recovery())

    authHandler := handlers.NewAuthHandler(cfg)
    postHandler := handlers.NewPostHandler(cfg)
    commentHandler := handlers.NewCommentHandler(cfg)
    userHandler := handlers.NewUserHandler(cfg)

    // Публичные маршруты (не требуют авторизации)
    auth := router.Group("/api/auth")
    {
        auth.POST("/register", authHandler.Register)
        auth.POST("/login", authHandler.Login)
    }

    // Публичные маршруты для постов
    api := router.Group("/api")
    {
        // Новости - публичный доступ
        api.GET("/posts", postHandler.GetPosts)
        api.GET("/posts/trending", postHandler.GetTrendingPosts)
        api.GET("/posts/:id", postHandler.GetPostByID)
        api.POST("/posts/save", postHandler.SavePost) 
        api.GET("/posts/:id/comments", commentHandler.GetComments)// Публичный для AI генерации
    }
    
    // Защищённые маршруты (требуют авторизацию)
    protected := router.Group("/api")
    protected.Use(middleware.AuthMiddleware(cfg))
    {
        // User
        protected.GET("/me", authHandler.Me)
        
        // Лайки
        protected.POST("/posts/:id/like", postHandler.LikePost)
        protected.GET("/posts/liked/me", postHandler.GetLikedPosts)
        
        // Комментарии
        protected.POST("/posts/:id/comments", commentHandler.CreateComment)
        protected.PUT("/comments/:id", commentHandler.UpdateComment)
        protected.DELETE("/comments/:id", commentHandler.DeleteComment)
        
        // Рекомендации (требуют авторизацию для персонализации)
        protected.GET("/posts/recommended", postHandler.GetRecommendedPosts)
        
        // Профиль пользователя
        protected.GET("/user/profile", userHandler.GetProfile)
        protected.PUT("/user/profile", userHandler.UpdateProfile)
        protected.POST("/user/change-password", userHandler.ChangePassword)
    }

    addr := cfg.ServerHost + ":" + cfg.ServerPort
    log.Printf("Server running on http://%s", addr)
    if err := router.Run(addr); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}