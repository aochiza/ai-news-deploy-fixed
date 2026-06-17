package models

import "time"

type User struct {
    ID        string    `json:"id"`
    Username  string    `json:"username"`
    Email     string    `json:"email"`
    AvatarURL *string   `json:"avatar_url,omitempty"`
    Interests []string  `json:"interests,omitempty"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type RegisterRequest struct {
    Username  string   `json:"username" binding:"required,min=3,max=50"`
    Email     string   `json:"email" binding:"required,email"`
    Password  string   `json:"password" binding:"required,min=6"`
    Interests []string `json:"interests,omitempty"`
}

type LoginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
    Token string `json:"token"`
    User  *User  `json:"user"`
}

type UpdateProfileRequest struct {
    Username  string   `json:"username" binding:"omitempty,min=3,max=50"`
    Interests []string `json:"interests,omitempty"`
}

type ChangePasswordRequest struct {
    OldPassword string `json:"old_password" binding:"required"`
    NewPassword string `json:"new_password" binding:"required,min=6"`
}

type ErrorResponse struct {
    Error string `json:"error"`
}