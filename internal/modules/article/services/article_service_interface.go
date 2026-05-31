package services

import (
	"blog/internal/modules/article/requests/articles"
	ArticleResponse "blog/internal/modules/article/responses"
	UserResponse "blog/internal/modules/user/responses"
)

type ArticleServiceInterface interface {
	GetFeaturedArticles() ArticleResponse.Articles
	GetStoriesArticles() ArticleResponse.Articles
	Find(id int) (ArticleResponse.Article, error)
	StoreAsUser(request articles.StoreRequest, user UserResponse.User, uploadedFiles []string) (ArticleResponse.Article, error)
	UpdateAsUser(id int, request articles.UpdateRequest, user UserResponse.User, uploadedFiles []string) (ArticleResponse.Article, error)
	Delete(id int) error
}
