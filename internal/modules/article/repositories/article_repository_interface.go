package repositories

import (
	ArticleModel "blog/internal/modules/article/models"
)

type ArticleRepositoryInterface interface {
	List(limit int) []ArticleModel.Article
	Find(id int) ArticleModel.Article
	Create(article ArticleModel.Article) ArticleModel.Article
	Update(article ArticleModel.Article) ArticleModel.Article
	Delete(id int) error
	CreateFile(file ArticleModel.File) ArticleModel.File
	DeleteFile(fileID uint) error
}
