package responses

import (
	userModel "blog/internal/modules/user/models"
)

type User struct {
	ID    uint
	Name  string
	Email string
	Image string
}

func ToUser(user userModel.User) User {
	return User{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Image: user.GetAvatar(),
	}
}
