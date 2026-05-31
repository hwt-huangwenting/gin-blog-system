package seeder

import (
	articleModel "blog/internal/modules/article/models"
	userModel "blog/internal/modules/user/models"
	"blog/pkg/database"

	//"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func Seed() {
	db := database.Connection()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("secret"), 12)
	if err != nil {
		log.Fatal("hash password error")
		return
	}

	// 创建多个用户，每个用户都有不同的头像
	users := []userModel.User{
		{
			Name:     "Alice Smith",
			Email:    "alice@example.com",
			Password: string(hashedPassword),
			Image:    "https://api.dicebear.com/7.x/adventurer/svg?seed=alice@example.com&size=128",
		},
		{
			Name:     "Bob Johnson",
			Email:    "bob@example.com",
			Password: string(hashedPassword),
			Image:    "https://api.dicebear.com/7.x/bottts/svg?seed=bob@example.com&size=128",
		},
		{
			Name:     "Carol Williams",
			Email:    "carol@example.com",
			Password: string(hashedPassword),
			Image:    "https://api.dicebear.com/7.x/avataaars/svg?seed=carol@example.com&size=128",
		},
	}

	for _, user := range users {
		db.Create(&user)
		log.Printf("User created successfully with email address %s\n", user.Email)
	}

	// 为每个用户创建文章
	articles := []articleModel.Article{
		{
			Title:   "如何开始学习编程",
			Content: "编程是一项有趣且有价值的技能。首先选择一门适合的编程语言，比如Python或Go...",
			UserID:  1,
		},
		{
			Title:   "Go语言入门指南",
			Content: "Go是一门简单高效的编程语言，由Google开发。它的特点是并发性能好，语法简洁...",
			UserID:  2,
		},
		{
			Title:   "Web开发最佳实践",
			Content: "在Web开发中，遵循最佳实践可以帮助我们写出更好的代码。包括代码组织、错误处理...",
			UserID:  3,
		},
	}

	for _, article := range articles {
		db.Create(&article)
		log.Printf("Article created successfully with title %s\n", article.Title)
	}

	log.Println("Seeder done ..")
}
