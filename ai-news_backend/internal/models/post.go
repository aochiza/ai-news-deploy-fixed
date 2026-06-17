package models

import "time"

type Post struct {
    ID            string    `json:"id"`
    Title         string    `json:"title"`
    Content       string    `json:"content"`
    ImageURL      *string   `json:"image_url,omitempty"`
    Category      *string   `json:"category,omitempty"`
    LikesCount    int       `json:"likes_count"`
    CommentsCount int       `json:"comments_count"`
    ViewsCount    int       `json:"views_count"`
    CreatedAt     time.Time `json:"created_at"`
}

type SavePostRequest struct {
    Title    string  `json:"title" binding:"required"`
    Content  string  `json:"content" binding:"required"`
    ImageURL *string `json:"image_url,omitempty"`
    Category *string `json:"category,omitempty"`
}

type PostListResponse struct {
    Posts      []Post `json:"posts"`
    TotalCount int    `json:"total_count"`
    Page       int    `json:"page"`
    Limit      int    `json:"limit"`
}