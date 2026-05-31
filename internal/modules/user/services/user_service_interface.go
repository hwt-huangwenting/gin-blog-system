package services

import (
	"blog/internal/modules/user/requests/auth"
	"blog/internal/modules/user/requests/profile"
	UserResponse "blog/internal/modules/user/responses"
)

type UserServiceInterface interface {
	Create(request auth.RegisterRequest) (UserResponse.User, error)
	CheckUserExists(email string) bool
	HandleUserLogin(request auth.LoginRequest) (UserResponse.User, error)
	UpdateProfile(userID uint, request profile.UpdateRequest) error
	Find(id uint) (UserResponse.User, error)
}
