package cmd

import (
	"blog/pkg/config"
	"blog/pkg/database"
	"fmt"
	"log"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(checkPasswordCmd)
}

var checkPasswordCmd = &cobra.Command{
	Use:   "check-password",
	Short: "Check if passwords are encrypted in database",
	Long:  "Query the database to verify password encryption",
	Run: func(cmd *cobra.Command, args []string) {
		checkPasswords()
	},
}

func checkPasswords() {
	// 初始化配置
	config.Set()

	// 连接数据库
	database.Connect()

	db := database.Connection()

	type User struct {
		Email    string
		Password string
	}

	var users []User

	// 查询所有用户的邮箱和密码
	result := db.Table("users").Select("email, password").Find(&users)
	if result.Error != nil {
		log.Printf("Error querying users: %v\n", result.Error)
		return
	}

	fmt.Println("\n密码加密验证结果:")
	fmt.Println("----------------------------------------")

	for _, user := range users {
		fmt.Printf("Email: %s\n", user.Email)
		fmt.Printf("Encrypted password: %s\n", user.Password)

		// 验证是否是 bcrypt 格式
		if len(user.Password) == 60 && user.Password[:4] == "$2a$" {
			fmt.Println("Status: ✅ 已加密 (bcrypt格式)")
		} else {
			fmt.Println("Status: ❌ 未加密")
		}
		fmt.Println("----------------------------------------")
	}
}
