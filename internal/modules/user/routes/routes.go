package routes

import (
	"blog/internal/middlewares"
	userCtrl "blog/internal/modules/user/controllers"

	"github.com/gin-gonic/gin"
)

func Routes(router *gin.Engine) {
	userController := userCtrl.NewAuth()

	// Guest routes
	guestGroup := router.Group("/")
	guestGroup.Use(middlewares.IsGuest())
	{
		guestGroup.GET("/login", userController.Login)
		guestGroup.POST("/login", userController.HandleLogin)
		guestGroup.GET("/register", userController.Register)
		guestGroup.POST("/register", userController.HandleRegister)
	}

	// Auth routes
	authGroup := router.Group("/")
	authGroup.Use(middlewares.IsAuth())
	{
		authGroup.POST("/logout", userController.HandleLogout)
		// ... other auth routes
	}

	profileController := userCtrl.NewProfile()

	// 添加个人信息路由组
	profileGroup := router.Group("/profile")
	profileGroup.Use(middlewares.IsAuth())
	{
		profileGroup.GET("", profileController.Show)
		profileGroup.POST("/update", profileController.Update)
	}
}
