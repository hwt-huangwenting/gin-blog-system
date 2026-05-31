package repositories

import (
	ArticleModel "blog/internal/modules/article/models"
	"blog/pkg/database"
	"gorm.io/gorm"
)

type CommentRepository struct {
	DB *gorm.DB
}

func NewCommentRepository() *CommentRepository {
	return &CommentRepository{
		DB: database.Connection(),
	}
}

func (r *CommentRepository) Create(comment ArticleModel.Comment) (ArticleModel.Comment, error) {
	result := r.DB.Create(&comment)
	if result.Error != nil {
		return comment, result.Error
	}
	
	r.DB.Preload("User").First(&comment, comment.ID)
	return comment, nil
}

func (r *CommentRepository) GetByArticleID(articleID uint) ([]ArticleModel.Comment, error) {
	var comments []ArticleModel.Comment
	result := r.DB.Where("article_id = ?", articleID).
		Joins("User").
		Order("created_at desc").
		Find(&comments)
	return comments, result.Error
}

func (r *CommentRepository) Delete(id uint) error {
	return r.DB.Delete(&ArticleModel.Comment{}, id).Error
}

func (r *CommentRepository) Find(id uint) (ArticleModel.Comment, error) {
	var comment ArticleModel.Comment
	result := r.DB.Preload("User").First(&comment, id)
	return comment, result.Error
} 