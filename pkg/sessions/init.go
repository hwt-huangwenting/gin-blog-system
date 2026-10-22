package sessions

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// secret 返回 cookie 会话的签名密钥。
// 优先读取环境变量 SESSION_SECRET；未配置时生成一次性随机密钥，
// 避免把可预测的密钥硬编码进仓库，代价是进程重启后会话失效。
func secret() []byte {
	if value := os.Getenv("SESSION_SECRET"); value != "" {
		return []byte(value)
	}

	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		log.Fatal("无法生成会话密钥，请设置 SESSION_SECRET 环境变量")
	}

	log.Println("未设置 SESSION_SECRET，本次启动使用随机会话密钥（重启后需重新登录）")
	return []byte(hex.EncodeToString(buf))
}

func Start(router *gin.Engine) {
	store := cookie.NewStore(secret())
	router.Use(sessions.Sessions("sessions", store))
}
