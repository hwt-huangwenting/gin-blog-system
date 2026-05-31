package services

import (
	userModel "blog/internal/modules/user/models"
	UserRepository "blog/internal/modules/user/repositories"
	"blog/internal/modules/user/requests/auth"
	"blog/internal/modules/user/requests/profile"
	UserResponse "blog/internal/modules/user/responses"
	"errors"
	"fmt"
	"hash/crc32"
	"net/url"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepository UserRepository.UserRepositoryInterface
}

func New() *UserService {
	return &UserService{
		userRepository: UserRepository.New(),
	}
}

// 生成头像URL的辅助函数
func generateAvatarURL(email string) string {
	styles := []string{"adventurer", "bottts", "avataaars", "pixel-art"}
	hash := int(crc32.ChecksumIEEE([]byte(email))) % len(styles)
	style := styles[hash]
	return fmt.Sprintf("https://api.dicebear.com/7.x/%s/svg?seed=%s&size=128",
		style, url.QueryEscape(email))
}

func (userService *UserService) Create(request auth.RegisterRequest) (UserResponse.User, error) {
	var user userModel.User
	var response UserResponse.User

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), 12)
	if err != nil {
		return response, errors.New("error hashing the password")
	}

	user.Name = request.Name
	user.Email = request.Email
	user.Password = string(hashedPassword)
	// 不需要手动设置 Image，会通过 BeforeSave 自动设置

	newUser := userService.userRepository.Create(user)
	if newUser.ID == 0 {
		return response, errors.New("error on creating the user")
	}

	return UserResponse.ToUser(newUser), nil
}

func (userService *UserService) CheckUserExists(email string) bool {
	user := userService.userRepository.FindByEmail(email)
	return user.ID != 0
}

func (userService *UserService) HandleUserLogin(request auth.LoginRequest) (UserResponse.User, error) {
	var response UserResponse.User
	existsUser := userService.userRepository.FindByEmail(request.Email)

	if existsUser.ID == 0 {
		return response, errors.New("该数据无效")
	}

	err := bcrypt.CompareHashAndPassword([]byte(existsUser.Password), []byte(request.Password))
	if err != nil {
		return response, errors.New("该数据无效")
	}

	return UserResponse.ToUser(existsUser), nil
}

func (userService *UserService) UpdateProfile(userID uint, request profile.UpdateRequest) error {
	user := userService.userRepository.FindByID(int(userID))
	if user.ID == 0 {
		return errors.New("用户不存在")
	}

	// 检查邮箱是否被其他用户使用
	if user.Email != request.Email {
		existingUser := userService.userRepository.FindByEmail(request.Email)
		if existingUser.ID != 0 && existingUser.ID != user.ID {
			return errors.New("该邮箱已被使用")
		}
	}

	// 更新用户信息
	user.Name = request.Name
	user.Email = request.Email
	// Image 会通过 BeforeSave 自动更新

	// 如果提供了新密码则更新密码
	if request.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.Password = string(hashedPassword)
	}

	userService.userRepository.Update(user)
	return nil
}

func (userService *UserService) HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", errors.New("error hashing the password")
	}
	return string(hashedPassword), nil
}

func (userService *UserService) CheckPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

func (userService *UserService) Find(id uint) (UserResponse.User, error) {
	var response UserResponse.User
	user := userService.userRepository.Find(id)

	if user.ID == 0 {
		return response, errors.New("user not found")
	}

	return UserResponse.ToUser(user), nil
}
