package cmd

import (
	"blog/pkg/config"
	"blog/pkg/database"
	"github.com/spf13/cobra"
	"log"
)

func init() {
	rootCmd.AddCommand(cleanCmd)
}

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Clean database",
	Long:  "Clean all data in database",
	Run: func(cmd *cobra.Command, args []string) {
		clean()
	},
}

func clean() {
	// 初始化配置
	config.Set()
	
	// 连接数据库
	database.Connect()
	
	db := database.Connection()
	
	// 删除所有文章（先删除外键关联的表）
	result := db.Exec("DELETE FROM articles")
	if result.Error != nil {
		log.Printf("Error deleting articles: %v\n", result.Error)
		return
	}
	
	// 删除所有用户
	result = db.Exec("DELETE FROM users")
	if result.Error != nil {
		log.Printf("Error deleting users: %v\n", result.Error)
		return
	}
	
	log.Println("Database cleaned successfully")
} 