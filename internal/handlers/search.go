package handlers

import (
	"blog/internal/modules/article/models"
	"blog/pkg/database"
	"strings"

	"github.com/gin-gonic/gin"
)

func SearchArticles(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))
	articles := []models.Article{}

	if query != "" {
		// 搜索文章标题
		database.DB.Where("title LIKE ?", "%"+query+"%").
			Preload("User"). // 预加载用户信息
			Order("created_at DESC").
			Find(&articles)
	}

	// 获取 AUTH，如果不存在则为 nil
	auth, exists := c.Get("AUTH")
	if !exists {
		auth = nil
	}

	c.HTML(200, "modules/search/html/index", gin.H{
		"Query":    query,
		"Articles": articles,
		"AUTH":     auth,
		"Count":    len(articles),
	})
}
