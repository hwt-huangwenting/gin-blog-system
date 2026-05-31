package migration

import (
	articleModels "blog/internal/modules/article/models"
	userModels "blog/internal/modules/user/models"
	"blog/pkg/database"
	"fmt"
	"log"
)

func Migrate() {
	db := database.Connection()

	// 检查 image 列是否存在，如果不存在才添加
	if !db.Migrator().HasColumn(&userModels.User{}, "image") {
		if err := db.Migrator().AddColumn(&userModels.User{}, "image"); err != nil {
			log.Printf("Error adding image column: %v\n", err)
		}
	}

	// 自动迁移所有模型
	err := db.AutoMigrate(
		&userModels.User{},
		&articleModels.Article{},
		&articleModels.Comment{},
		&articleModels.File{},
	)
	if err != nil {
		log.Fatal("Can't migrate")
		return
	}

	fmt.Println("Migration done ..")
}
