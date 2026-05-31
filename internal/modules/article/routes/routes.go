package routes

import (
	"blog/internal/handlers"
	"blog/internal/middlewares"
	articleCtrl "blog/internal/modules/article/controllers"

	"github.com/gin-gonic/gin"
)

func Routes(router *gin.Engine) {
	articlesController := articleCtrl.New()

	// 添加搜索路由，不需要认证
	router.GET("/search", handlers.SearchArticles)

	// 文章详情路由
	router.GET("/articles/:id", articlesController.Show)

	authGroup := router.Group("/articles")
	authGroup.Use(middlewares.IsAuth())
	{
		authGroup.GET("/create", articlesController.Create)
		authGroup.POST("/store", articlesController.Store)
		authGroup.GET("/edit/:id", articlesController.Edit)
		authGroup.POST("/update/:id", articlesController.Update)
		authGroup.POST("/delete/:id", articlesController.Delete)
		authGroup.POST("/:id/comments", articlesController.StoreComment)
		authGroup.POST("/:id/comment/:comment_id/delete", articlesController.DeleteComment)
	}
}
