package controllers

import (
	ArticleModel "blog/internal/modules/article/models"
	ArticleRepo "blog/internal/modules/article/repositories"
	"blog/internal/modules/article/requests/articles"
	"blog/internal/modules/article/requests/comments"
	ArticleService "blog/internal/modules/article/services"
	"blog/internal/modules/user/helpers"
	"blog/pkg/converters"
	"blog/pkg/errors"
	"blog/pkg/html"
	"blog/pkg/old"
	"blog/pkg/sessions"
	"blog/pkg/upload"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	articleService    ArticleService.ArticleServiceInterface
	commentRepository *ArticleRepo.CommentRepository
}

func New() *Controller {
	return &Controller{
		articleService:    ArticleService.New(),
		commentRepository: ArticleRepo.NewCommentRepository(),
	}
}

func (controller *Controller) Show(c *gin.Context) {
	// Get the article
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		html.Render(c, http.StatusInternalServerError, "templates/errors/html/500", gin.H{"title": "Server error", "message": "error converting the id"})
		return
	}

	// Find the article from the database
	article, err := controller.articleService.Find(id)

	// If the article is not found, show error page
	if err != nil {
		html.Render(c, http.StatusNotFound, "templates/errors/html/404", gin.H{"title": "Page not found", "message": err.Error()})
		return
	}

	// if article found, render article template
	html.Render(c, http.StatusOK, "modules/article/html/show", gin.H{"title": "Show article", "article": article})
}

func (controller *Controller) Create(c *gin.Context) {
	html.Render(c, http.StatusOK, "modules/article/html/create", gin.H{"title": "Create article"})
}

func (controller *Controller) Store(c *gin.Context) {
	// validate the request
	var request articles.StoreRequest
	// This will infer what binder to use depending on the content-type header.
	if err := c.ShouldBind(&request); err != nil {
		errors.Init()
		errors.SetFromErrors(err)
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))

		old.Init()
		old.Set(c)
		sessions.Set(c, "old", converters.UrlValuesToString(old.Get()))

		c.Redirect(http.StatusFound, "/articles/create")
		return
	}

	// 处理文件上传
	form, err := c.MultipartForm()
	if err != nil {
		c.Redirect(http.StatusFound, "/articles/create")
		return
	}

	files := form.File["files"]
	var uploadedFiles []string

	for _, file := range files {
		filename, err := upload.SaveFile(file, "uploads/files")
		if err != nil {
			errors.Init()
			errors.Add("files", err.Error())
			sessions.Set(c, "errors", converters.MapToString(errors.Get()))
			c.Redirect(http.StatusFound, "/articles/create")
			return
		}
		uploadedFiles = append(uploadedFiles, filename)
	}

	user := helpers.Auth(c)

	// Create the article
	article, err := controller.articleService.StoreAsUser(request, user, uploadedFiles)

	// Check if there is any error on the article creation
	if err != nil {
		c.Redirect(http.StatusFound, "/articles/create")
		return
	}

	c.Redirect(http.StatusFound, fmt.Sprintf("/articles/%d", article.ID))
}

func (controller *Controller) Edit(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		html.Render(c, http.StatusInternalServerError, "templates/errors/html/500", gin.H{
			"title":   "Server error",
			"message": "error converting the id",
		})
		return
	}

	article, err := controller.articleService.Find(id)
	if err != nil {
		html.Render(c, http.StatusNotFound, "templates/errors/html/404", gin.H{
			"title":   "Page not found",
			"message": err.Error(),
		})
		return
	}

	// 检查文章是否属于当前用户
	user := helpers.Auth(c)
	if article.User.ID != user.ID {
		html.Render(c, http.StatusForbidden, "templates/errors/html/403", gin.H{
			"title":   "Forbidden",
			"message": "You don't have permission to edit this article",
		})
		return
	}

	html.Render(c, http.StatusOK, "modules/article/html/edit", gin.H{
		"title":   "Edit article",
		"article": article,
	})
}

func (controller *Controller) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	var request articles.UpdateRequest
	if err := c.ShouldBind(&request); err != nil {
		errors.Init()
		errors.SetFromErrors(err)
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, fmt.Sprintf("/articles/edit/%d", id))
		return
	}

	// 处理文件上传
	form, err := c.MultipartForm()
	var uploadedFiles []string
	if err == nil && form.File != nil {
		files := form.File["files[]"]
		for _, file := range files {
			filename, err := upload.SaveFile(file, "uploads/files")
			if err != nil {
				errors.Init()
				errors.Add("files", err.Error())
				sessions.Set(c, "errors", converters.MapToString(errors.Get()))
				c.Redirect(http.StatusFound, fmt.Sprintf("/articles/edit/%d", id))
				return
			}
			uploadedFiles = append(uploadedFiles, filename)
		}
	}

	user := helpers.Auth(c)
	article, err := controller.articleService.UpdateAsUser(id, request, user, uploadedFiles)
	if err != nil {
		c.Redirect(http.StatusFound, fmt.Sprintf("/articles/edit/%d", id))
		return
	}

	c.Redirect(http.StatusFound, fmt.Sprintf("/articles/%d", article.ID))
}

func (controller *Controller) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	// 获取文章信息
	article, err := controller.articleService.Find(id)
	if err != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	// 检查文章是否属于当前用户
	user := helpers.Auth(c)
	if article.User.ID != user.ID {
		c.Redirect(http.StatusFound, "/")
		return
	}

	// 删除文章
	err = controller.articleService.Delete(id)
	if err != nil {
		c.Redirect(http.StatusFound, fmt.Sprintf("/articles/%d", id))
		return
	}

	c.Redirect(http.StatusFound, "/")
}

func (controller *Controller) StoreComment(c *gin.Context) {
	// 1. 先获取文章ID
	articleID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	// 2. 验证评论内容
	var request comments.StoreRequest
	if err := c.ShouldBind(&request); err != nil {
		errors.Init()
		errors.SetFromErrors(err)
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, fmt.Sprintf("/articles/%d", articleID))
		return
	}

	// 3. 获取当前用户
	user := helpers.Auth(c)
	if user.ID == 0 {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	// 4. 创建评论
	comment := ArticleModel.Comment{
		Content:   request.Content,
		ArticleID: uint(articleID),
		UserID:    user.ID,
	}

	// 5. 保存评论
	_, err = controller.commentRepository.Create(comment)
	if err != nil {
		errors.Init()
		errors.Add("comment", "Error creating comment")
		sessions.Set(c, "errors", converters.MapToString(errors.Get()))
		c.Redirect(http.StatusFound, fmt.Sprintf("/articles/%d", articleID))
		return
	}

	// 6. 重定向回文章页面
	c.Redirect(http.StatusFound, fmt.Sprintf("/articles/%d", articleID))
}

func (controller *Controller) DeleteComment(c *gin.Context) {
	// 获取评论ID
	commentID, err := strconv.Atoi(c.Param("comment_id"))
	if err != nil {
		log.Printf("Error converting comment_id: %v", err)
		c.Redirect(http.StatusFound, "/")
		return
	}

	// 获取文章ID
	articleID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		log.Printf("Error converting article_id: %v", err)
		c.Redirect(http.StatusFound, "/")
		return
	}

	// 获取评论信息
	comment, err := controller.commentRepository.Find(uint(commentID))
	if err != nil {
		log.Printf("Error finding comment: %v", err)
		c.Redirect(http.StatusFound, fmt.Sprintf("/articles/%d", articleID))
		return
	}

	// 检查评论是否属于当前用户
	user := helpers.Auth(c)
	if user.ID == 0 {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	if comment.UserID != user.ID {
		log.Printf("Unauthorized delete attempt: comment %d by user %d", commentID, user.ID)
		c.Redirect(http.StatusFound, fmt.Sprintf("/articles/%d", articleID))
		return
	}

	// 删除评论
	err = controller.commentRepository.Delete(uint(commentID))
	if err != nil {
		log.Printf("Error deleting comment: %v", err)
		c.Redirect(http.StatusFound, fmt.Sprintf("/articles/%d", articleID))
		return
	}

	c.Redirect(http.StatusFound, fmt.Sprintf("/articles/%d", articleID))
}
