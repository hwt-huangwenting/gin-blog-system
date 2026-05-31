package controllers

import (
	"blog/internal/modules/user/requests/auth"
	UserService "blog/internal/modules/user/services"
	"blog/pkg/converters"
	"blog/pkg/errors"
	"blog/pkg/html"
	"blog/pkg/old"
	"blog/pkg/sessions"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	userService UserService.UserServiceInterface
}

func NewAuth() *AuthController {
	return &AuthController{
		userService: UserService.New(),
	}
}

func (controller *AuthController) Register(c *gin.Context) {
	html.Render(c, http.StatusOK, "modules/auth/html/register", gin.H{
		"title": "Register",
	})
}

func (controller *AuthController) HandleRegister(c *gin.Context) {
	var request auth.RegisterRequest
	if err := c.ShouldBind(&request); err != nil {
		errors.Init()
		errors.SetFromErrors(err)
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))

		old.Init()
		old.Set(c)
		sessions.Set(c, "old", converters.UrlValuesToString(old.Get()))

		c.Redirect(http.StatusFound, "/register")
		return
	}

	if controller.userService.CheckUserExists(request.Email) {
		errors.Init()
		errors.Add("email", "该邮箱已被注册")
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))

		old.Init()
		old.Set(c)
		sessions.Set(c, "old", converters.UrlValuesToString(old.Get()))

		c.Redirect(http.StatusFound, "/register")
		return
	}

	user, err := controller.userService.Create(request)
	if err != nil {
		c.Redirect(http.StatusFound, "/register")
		return
	}

	sessions.Set(c, "auth", fmt.Sprintf("%d", user.ID))
	c.Redirect(http.StatusFound, "/")
}

func (controller *AuthController) Login(c *gin.Context) {
	html.Render(c, http.StatusOK, "modules/auth/html/login", gin.H{
		"title": "Login",
	})
}

func (controller *AuthController) HandleLogin(c *gin.Context) {
	var request auth.LoginRequest
	if err := c.ShouldBind(&request); err != nil {
		errors.Init()
		errors.SetFromErrors(err)
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))

		old.Init()
		old.Set(c)
		sessions.Set(c, "old", converters.UrlValuesToString(old.Get()))

		c.Redirect(http.StatusFound, "/login")
		return
	}

	user, err := controller.userService.HandleUserLogin(request)
	if err != nil {
		errors.Init()
		errors.Add("email", "邮箱或密码错误")
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))

		old.Init()
		old.Set(c)
		sessions.Set(c, "old", converters.UrlValuesToString(old.Get()))

		c.Redirect(http.StatusFound, "/login")
		return
	}

	sessions.Set(c, "auth", fmt.Sprintf("%d", user.ID))
	c.Redirect(http.StatusFound, "/")
}

func (controller *AuthController) HandleLogout(c *gin.Context) {
	sessions.Remove(c, "auth")
	c.Redirect(http.StatusFound, "/")
}
