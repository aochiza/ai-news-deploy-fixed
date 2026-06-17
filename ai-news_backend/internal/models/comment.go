package models

import "time"

type Comment struct {
    ID        int       `json:"id"`
    UserID    string    `json:"user_id"`
    PostID    string    `json:"post_id"`
    Content   string    `json:"content"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type CreateCommentRequest struct {
    Content string `json:"content" binding:"required,min=1,max=1000"`
}

type CommentListResponse struct {
    Comments   []Comment `json:"comments"`
    TotalCount int       `json:"total_count"`
    Page       int       `json:"page"`
    Limit      int       `json:"limit"`
}