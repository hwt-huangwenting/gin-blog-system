package repositories

import (
	userModel "blog/internal/modules/user/models"
	"blog/pkg/database"

	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func New() *UserRepository {
	return &UserRepository{
		DB: database.Connection(),
	}
}

func (userRepository *UserRepository) Create(user userModel.User) userModel.User {
	var newUser userModel.User

	userRepository.DB.Create(&user).Scan(&newUser)

	return newUser
}

func (userRepository *UserRepository) FindByEmail(email string) userModel.User {
	var user userModel.User

	userRepository.DB.First(&user, "email = ?", email)

	return user
}

func (userRepository *UserRepository) FindByID(id int) userModel.User {
	var user userModel.User

	userRepository.DB.First(&user, id)

	return user
}

func (userRepository *UserRepository) Find(id uint) userModel.User {
	var user userModel.User
	userRepository.DB.First(&user, id)
	return user
}

func (userRepository *UserRepository) Update(user userModel.User) error {
	result := userRepository.DB.Save(&user)
	return result.Error
}
