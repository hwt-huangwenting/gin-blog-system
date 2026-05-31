package models

import (
	"blog/internal/modules/user/models"
	"path/filepath"
	"strings"

	"gorm.io/gorm"
)

type Article struct {
	gorm.Model
	Title    string `gorm:"varchar:191"`
	Content  string `gorm:"text"`
	UserID   uint
	User     models.User
	Comments []Comment
	Files    []File
}


// File 文件模型
type File struct {
	gorm.Model
	Filename  string
	Path      string
	ArticleID uint
	Article   Article
}

// IsImage 判断文件是否为图片
func (f *File) IsImage() bool {
	ext := strings.ToLower(filepath.Ext(f.Path))
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif"
}
