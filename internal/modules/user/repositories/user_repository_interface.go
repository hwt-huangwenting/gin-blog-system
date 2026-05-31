package repositories

import (
	userModel "blog/internal/modules/user/models"
)

type UserRepositoryInterface interface {
	Create(user userModel.User) userModel.User
	FindByEmail(email string) userModel.User
	Find(id uint) userModel.User
	FindByID(id int) userModel.User
	Update(user userModel.User) error
}
