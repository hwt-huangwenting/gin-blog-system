package models

import (
	"fmt"
	"hash/crc32"
	"net/url"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `gorm:"varchar:191"`
	Email    string `gorm:"varchar:191;unique"`
	Password string `gorm:"varchar:191"`
	Image    string `gorm:"varchar:255"`
}

// GetAvatar 获取用户头像
func (u *User) GetAvatar() string {
	if u.Image != "" {
		return u.Image
	}

	// 如果没有设置头像，生成一个默认的
	styles := []string{"adventurer", "bottts", "avataaars", "pixel-art"}
	hash := int(crc32.ChecksumIEEE([]byte(u.Email))) % len(styles)
	style := styles[hash]

	return fmt.Sprintf("https://api.dicebear.com/7.x/%s/svg?seed=%s&size=128",
		style, url.QueryEscape(u.Email))
}

// BeforeSave 在保存前设置默认头像
func (u *User) BeforeSave(tx *gorm.DB) error {
	if u.Image == "" {
		u.Image = u.GetAvatar()
	}
	return nil
}
