package services

import (
	ArticleModel "blog/internal/modules/article/models"
	ArticleRepository "blog/internal/modules/article/repositories"
	"blog/internal/modules/article/requests/articles"
	ArticleResponse "blog/internal/modules/article/responses"
	UserResponse "blog/internal/modules/user/responses"
	"errors"
)

// ArticleService 用于处理文章相关的业务逻辑
type ArticleService struct {
	articleRepository ArticleRepository.ArticleRepositoryInterface
}

// New 创建并返回一个新的 ArticleService 实例
func New() *ArticleService {
	return &ArticleService{
		articleRepository: ArticleRepository.New(),
	}
}

// GetFeaturedArticles 获取推荐的文章
func (articleService *ArticleService) GetFeaturedArticles() ArticleResponse.Articles {
	articles := articleService.articleRepository.List(4)

	return ArticleResponse.ToArticles(articles)
}

// GetStoriesArticles 获取故事类型的文章
func (articleService *ArticleService) GetStoriesArticles() ArticleResponse.Articles {
	articles := articleService.articleRepository.List(6)

	return ArticleResponse.ToArticles(articles)
}

// Find 根据 ID 查找文章
func (articleService *ArticleService) Find(id int) (ArticleResponse.Article, error) {
	var response ArticleResponse.Article

	article := articleService.articleRepository.Find(id)

	if article.ID == 0 {
		return response, errors.New("article not found")
	}

	return ArticleResponse.ToArticle(article), nil
}

// StoreAsUser 以用户身份存储一篇文章
func (articleService *ArticleService) StoreAsUser(request articles.StoreRequest, user UserResponse.User, uploadedFiles []string) (ArticleResponse.Article, error) {
	var article ArticleModel.Article
	var response ArticleResponse.Article

	article.Title = request.Title
	article.Content = request.Content
	article.UserID = user.ID

	// 创建文章
	newArticle := articleService.articleRepository.Create(article)
	if newArticle.ID == 0 {
		return response, errors.New("error in creating the article")
	}

	// 保存文件信息
	for _, filename := range uploadedFiles {
		file := ArticleModel.File{
			Filename:  filename,
			Path:      filename,
			ArticleID: newArticle.ID,
		}
		articleService.articleRepository.CreateFile(file)
	}

	// 重新获取包含文件的文章
	article = articleService.articleRepository.Find(int(newArticle.ID))
	return ArticleResponse.ToArticle(article), nil
}

// UpdateAsUser 以用户身份更新一篇文章
func (articleService *ArticleService) UpdateAsUser(id int, request articles.UpdateRequest, user UserResponse.User, uploadedFiles []string) (ArticleResponse.Article, error) {
	var response ArticleResponse.Article

	// 获取文章
	article := articleService.articleRepository.Find(id)
	if article.ID == 0 {
		return response, errors.New("article not found")
	}

	// 检查文章是否属于该用户
	if article.UserID != user.ID {
		return response, errors.New("you don't have permission to edit this article")
	}

	// 更新文章基本信息
	article.Title = request.Title
	article.Content = request.Content

	// 删除选中的文件
	if len(request.DeleteFiles) > 0 {
		for _, fileID := range request.DeleteFiles {
			articleService.articleRepository.DeleteFile(fileID)
		}
	}

	// 添加新文件
	for _, filename := range uploadedFiles {
		file := ArticleModel.File{
			Filename:  filename,
			Path:      filename,
			ArticleID: article.ID,
		}
		articleService.articleRepository.CreateFile(file)
	}

	// 更新文章
	updatedArticle := articleService.articleRepository.Update(article)
	if updatedArticle.ID == 0 {
		return response, errors.New("error in updating the article")
	}

	// 重新获取包含最新文件的文章
	article = articleService.articleRepository.Find(id)
	return ArticleResponse.ToArticle(article), nil
}

func (articleService *ArticleService) Delete(id int) error {
	return articleService.articleRepository.Delete(id)
}
