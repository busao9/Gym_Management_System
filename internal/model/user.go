// Package model 定义了系统中使用的数据模型
package model

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User 表示系统中的用户
type User struct {
	ID           uint           `json:"id" gorm:"primaryKey"`            // 用户ID
	Username     string         `json:"username" gorm:"unique;not null"` // 用户名
	Email        string         `json:"email" gorm:"unique;not null"`    // 邮箱地址
	PasswordHash string         `json:"-" gorm:"not null"`               // 密码哈希值
	Profile      UserProfile    `json:"profile" gorm:"embedded"`         // 用户个人资料
	CreatedAt    time.Time      `json:"created_at"`                      // 创建时间
	UpdatedAt    time.Time      `json:"updated_at"`                      // 更新时间
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`                  // 删除时间（软删除）
}

// UserProfile 表示用户的个人资料信息
type UserProfile struct {
	Age    int    `json:"age" gorm:"default:0"`           // 年龄
	Gender string `json:"gender" gorm:"type:varchar(10)"` // 性别：男/女/其他
}

// SetPassword 哈希并设置用户密码
// 参数：
// - password: 原始密码字符串
// 返回值：
// - error: 密码哈希过程中可能出现的错误
func (u *User) SetPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

// CheckPassword 验证用户密码
// 参数：
// - password: 要验证的密码字符串
// 返回值：
// - bool: 密码是否正确
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}
