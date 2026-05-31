package html

import (
	"blog/internal/providers/view"

	"github.com/gin-gonic/gin"
)

func Render(c *gin.Context, code int, name string, data gin.H) {
	data = view.BuildViewData(c, data)

	data["showAuthNav"] = true
	data["showUserNav"] = false

	c.HTML(code, name, data)
}
