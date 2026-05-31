package view

import (
	"blog/internal/modules/user/helpers"
	"blog/pkg/converters"
	"blog/pkg/sessions"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func BuildViewData(c *gin.Context, data gin.H) gin.H {
	if data == nil {
		data = gin.H{}
	}

	// 基础数据
	data["APP_NAME"] = viper.Get("App.Name")
	data["ERRORS"] = converters.StringToMap(sessions.Flash(c, "errors"))
	data["OLD"] = converters.StringToUrlValues(sessions.Flash(c, "old"))

	// 获取当前认证用户
	authID := sessions.Get(c, "auth")
	if authID == "" {
		data["AUTH"] = nil
	} else {
		auth := helpers.Auth(c)
		data["AUTH"] = auth
	}

	return data
}
