package router

import (
	"blog/internal/modules/article/routes"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	// 加载所有模板
	r.LoadHTMLGlob("internal/templates/**/*.tmpl")

	// 注册文章相关路由（包括搜索）
	routes.Routes(r)

	// ... 其他路由组
}
