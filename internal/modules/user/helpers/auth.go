package helpers

import (
	UserRepository "blog/internal/modules/user/repositories"
	"blog/internal/modules/user/responses"
	UserResponse "blog/internal/modules/user/responses"
	"blog/pkg/sessions"
	"strconv"

	"github.com/gin-gonic/gin"
)

func Auth(c *gin.Context) UserResponse.User {
	var user responses.User

	authID := sessions.Get(c, "auth")
	if authID == "" {
		return user
	}

	userID, _ := strconv.Atoi(authID)
	if userID == 0 {
		return user
	}

	userRepo := UserRepository.New()
	dbUser := userRepo.FindByID(userID)
	if dbUser.ID == 0 {
		return user
	}

	return UserResponse.ToUser(dbUser)
}
