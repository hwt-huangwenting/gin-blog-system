package controllers

import (
	"blog/internal/modules/user/requests/profile"
	UserService "blog/internal/modules/user/services"
	"blog/pkg/converters"
	"blog/pkg/errors"
	"blog/pkg/html"
	"blog/pkg/old"
	"blog/pkg/sessions"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProfileController struct {
	userService UserService.UserServiceInterface
}

func NewProfile() *ProfileController {
	return &ProfileController{
		userService: UserService.New(),
	}
}

func (controller *ProfileController) Show(c *gin.Context) {
	authID := sessions.Get(c, "auth")
	userID, _ := strconv.Atoi(authID)

	user, err := controller.userService.Find(uint(userID))
	if err != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	html.Render(c, http.StatusOK, "modules/profile/html/show", gin.H{
		"title": "个人信息",
		"user":  user,
	})
}

func (controller *ProfileController) Update(c *gin.Context) {
	var request profile.UpdateRequest
	if err := c.ShouldBind(&request); err != nil {
		errors.Init()
		errors.SetFromErrors(err)
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))

		old.Init()
		old.Set(c)
		sessions.Set(c, "old", converters.UrlValuesToString(old.Get()))

		c.Redirect(http.StatusFound, "/profile")
		return
	}

	authID := sessions.Get(c, "auth")
	userID, _ := strconv.Atoi(authID)

	err := controller.userService.UpdateProfile(uint(userID), request)
	if err != nil {
		errors.Init()
		errors.Add("error", err.Error())
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))

		old.Init()
		old.Set(c)
		sessions.Set(c, "old", converters.UrlValuesToString(old.Get()))

		c.Redirect(http.StatusFound, "/profile")
		return
	}

	c.Redirect(http.StatusFound, "/profile")
}
