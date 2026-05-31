package responses

import (
	ArticleModel "blog/internal/modules/article/models"
	UserResponse "blog/internal/modules/user/responses"
	"fmt"
	"path/filepath"
	"strings"
)

// File 响应结构体
type File struct {
	ID       uint
	Filename string
	Path     string
	IsImage  bool
}

type Comment struct {
	ID        uint
	Content   string
	CreatedAt string
	User      UserResponse.User
}

type Article struct {
	ID               uint
	Image            string
	Title            string
	Content          string
	FormattedContent []string
	CreatedAt        string
	User             UserResponse.User
	Comments         []Comment
	Files            []File
}

type Articles struct {
	Data []Article
}

// 判断文件是否为图片
func isImageFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif"
}

// ToFile 转换文件模型到响应结构
func ToFile(file ArticleModel.File) File {
	return File{
		ID:       file.ID,
		Filename: file.Filename,
		Path:     file.Path,
		IsImage:  isImageFile(file.Path),
	}
}

func formatContent(content string) []string {
	// 按换行符分割内容
	paragraphs := strings.Split(content, "\n")

	// 过滤空段落并清理每段的空白字符
	var formatted []string
	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		if p != "" {
			formatted = append(formatted, p)
		}
	}

	return formatted
}

func getPreviewContent(content string, length int) string {
	// 如果内容长度小于预览长度，直接返回
	if len(content) <= length {
		return content
	}

	// 截取指定长度的内容
	preview := content[:length]

	// 添加省略号
	preview += "..."

	return preview
}

func ToComment(comment ArticleModel.Comment) Comment {
	return Comment{
		ID:        comment.ID,
		Content:   comment.Content,
		CreatedAt: comment.CreatedAt.Format("2006-01-02 15:04:05"),
		User:      UserResponse.ToUser(comment.User),
	}
}

func ToArticle(article ArticleModel.Article) Article {
	comments := make([]Comment, 0)
	for _, comment := range article.Comments {
		comments = append(comments, ToComment(comment))
	}

	files := make([]File, 0)
	for _, file := range article.Files {
		files = append(files, ToFile(file))
	}
// 根据文章标题匹配对应图片
var imagePath string
switch {
case strings.Contains(article.Title, "羽球飞扬：我的羽毛球成长之路"):
	imagePath = "/assets/img/hwttt/8.jpg"
case strings.Contains(article.Title, "射击之旅：瞄准目标，锤炼身心"):
	imagePath = "/assets/img/hwttt/6.jpg"
case strings.Contains(article.Title, "马背驰骋：马术运动的探索与感悟"):
	imagePath = "/assets/img/hwttt/9.jpg"
case strings.Contains(article.Title, "泳往直前：泳池中的探索与精进"):
	imagePath = "/assets/img/hwttt/10.jpg"
case strings.Contains(article.Title, "跑步塑形：一门汗水与坚持的艺术"):
	imagePath = "/assets/img/hwttt/11.jpg"
case strings.Contains(article.Title, "足球逐梦：绿茵场上的成长与蜕变"):
	imagePath = "/assets/img/hwttt/7.jpg"
case strings.Contains(article.Title, "骑行之路：两轮上的热血与技巧"):
	imagePath = "/assets/img/hwttt/2.jpg"
case strings.Contains(article.Title, "跃动的旋律：我热爱的跳绳之旅"):
	imagePath = "/assets/img/hwttt/4.jpg"
case strings.Contains(article.Title, "乒乓之道：我的真实技巧、实战与感悟"):
		imagePath = "/assets/img/hwttt/5.jpg"
case strings.Contains(article.Title, "篮球之路：有关热血与技巧的融合"):
		imagePath = "/assets/img/hwttt/3.jpg"
case strings.Contains(article.Title, "瑜伽育我：身心合一的修行之旅"):
		imagePath = "/assets/img/hwttt/瑜伽.jpg"
case strings.Contains(article.Title, "我的减肥大作战：通过运动铸就全新自我"):
		imagePath = "/assets/img/hwttt/14.jpg"


default:
	imagePath = "/assets/img/hwttt/13.jpg" // 默认图片
}
	// imageNumber := article.ID%3 + 1
	// imagePath := fmt.Sprintf("/assets/img/hwttt/%d.jpg", imageNumber)

	return Article{
		ID:               article.ID,
		Title:            article.Title,
		Content:          getPreviewContent(article.Content, 100),
		FormattedContent: formatContent(article.Content),
		Image:            imagePath,
		CreatedAt:        fmt.Sprintf("%d/%02d/%02d", article.CreatedAt.Year(), article.CreatedAt.Month(), article.CreatedAt.Day()),
		User:             UserResponse.ToUser(article.User),
		Comments:         comments,
		Files:            files,
	}
}

func ToArticles(articles []ArticleModel.Article) Articles {
	var response Articles

	for _, article := range articles {
		response.Data = append(response.Data, ToArticle(article))
	}

	return response
}
