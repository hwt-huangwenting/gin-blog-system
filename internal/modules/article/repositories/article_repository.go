package repositories

import (
 ArticleModel "blog/internal/modules/article/models"
 "blog/pkg/database"
 "os"
 "path/filepath"

 "gorm.io/gorm"
)

// ArticleRepository 定义了一个文章存储库结构体，用于操作文章数据
type ArticleRepository struct {
 DB *gorm.DB
}

// New 创建并返回一个新的 ArticleRepository 实例
func New() *ArticleRepository {
 return &ArticleRepository{
  DB: database.Connection(),
 }
}

// List 返回指定数量的文章列表，文章将随机排序，并预加载相关用户和评论信息
func (articleRepository *ArticleRepository) List(limit int) []ArticleModel.Article {
 var articles []ArticleModel.Article

 articleRepository.DB.Preload("User").
  Preload("Comments", func(db *gorm.DB) *gorm.DB {
   return db.Order("created_at DESC")
  }).
  Preload("Comments.User").
  Limit(limit).
  Order("rand()").
  Find(&articles)

 return articles
}

// Find 根据文章ID查找单篇文章，并预加载相关用户、评论及其用户的详细信息
func (articleRepository *ArticleRepository) Find(id int) ArticleModel.Article {
 var article ArticleModel.Article

 articleRepository.DB.Preload("User").
  Preload("Comments", func(db *gorm.DB) *gorm.DB {
   return db.Order("created_at DESC")
  }).
  Preload("Comments.User").
  Preload("Files").
  First(&article, id)

 return article
}

// Create 创建一篇文章并返回创建后的新文章对象
func (articleRepository *ArticleRepository) Create(article ArticleModel.Article) ArticleModel.Article {
 var newArticle ArticleModel.Article

 articleRepository.DB.Create(&article).Scan(&newArticle)

 return newArticle
}

// Update 更新指定文章的信息并返回更新后的文章对象
func (articleRepository *ArticleRepository) Update(article ArticleModel.Article) ArticleModel.Article {
 var updatedArticle ArticleModel.Article

 articleRepository.DB.Model(&article).Updates(article).Scan(&updatedArticle)

 return updatedArticle
}

// Delete 根据文章ID删除文章，并返回操作过程中的错误（如果有）
func (articleRepository *ArticleRepository) Delete(id int) error {
 return articleRepository.DB.Delete(&ArticleModel.Article{}, id).Error
}

// CreateFile 创建一个文件并返回创建后的文件对象
func (articleRepository *ArticleRepository) CreateFile(file ArticleModel.File) ArticleModel.File {
 var newFile ArticleModel.File
 articleRepository.DB.Create(&file).Scan(&newFile)
 return newFile
}

// DeleteFile 根据文件ID删除文件，包括物理文件和数据库记录，并返回操作过程中的错误（如果有）
func (articleRepository *ArticleRepository) DeleteFile(fileID uint) error {
 var file ArticleModel.File
 if err := articleRepository.DB.First(&file, fileID).Error; err != nil {
  return err
 }

 // 删除物理文件
 filePath := filepath.Join("uploads/files", file.Path)
 if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
  return err
 }

 // 删除数据库记录
 return articleRepository.DB.Delete(&file).Error
}