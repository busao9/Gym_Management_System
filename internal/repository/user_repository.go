// Package repository 定义了系统中使用的数据仓库
package repository

import (
	"github.com/gym-management-system/internal/model"
	"gorm.io/gorm"
)

// UserRepository 处理用户相关的数据库操作
type UserRepository struct {
	db *gorm.DB // 数据库连接
}

// NewUserRepository 创建一个新的UserRepository实例
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create 在数据库中创建一个新用户
// 参数：
// - user: 要创建的用户对象
// 返回值：
// - error: 创建过程中可能出现的错误
func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// FindByID 通过ID查找用户
// 参数：
// - id: 用户ID
// 返回值：
// - *model.User: 找到的用户对象
// - error: 查找过程中可能出现的错误
func (r *UserRepository) FindByID(id uint) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByUsername 通过用户名查找用户
// 参数：
// - username: 用户名
// 返回值：
// - *model.User: 找到的用户对象
// - error: 查找过程中可能出现的错误
func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail 通过邮箱查找用户
// 参数：
// - email: 邮箱地址
// 返回值：
// - *model.User: 找到的用户对象
// - error: 查找过程中可能出现的错误
func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Update 更新用户信息
// 参数：
// - user: 要更新的用户对象
// 返回值：
// - error: 更新过程中可能出现的错误
func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}
