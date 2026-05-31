package upload

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 允许上传的文件类型
var AllowedFileTypes = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".pdf":  true,
	".doc":  true,
	".docx": true,
}

// 最大文件大小 (10MB)
const MaxFileSize = 10 << 20

// SaveFile 保存上传的文件
func SaveFile(file *multipart.FileHeader, uploadDir string) (string, error) {
	// 检查文件大小
	if file.Size > MaxFileSize {
		return "", fmt.Errorf("文件大小超过限制")
	}

	// 检查文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !AllowedFileTypes[ext] {
		return "", fmt.Errorf("不支持的文件类型")
	}

	// 创建上传目录
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", err
	}

	// 生成唯一文件名
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	filePath := filepath.Join(uploadDir, filename)

	// 创建目标文件
	dst, err := os.Create(filePath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	// 打开源文件
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// 将上传的文件内容复制到新文件中
	if _, err = io.Copy(dst, src); err != nil {
		return "", err
	}

	// 返回文件的相对路径
	return filename, nil
}
