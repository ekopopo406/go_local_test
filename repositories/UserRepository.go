package repositories

import (
	"errors"
	"fmt"
	"go_web_test/models"

	"gorm.io/gorm"
)

// UserRepository 结构体
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository 构造函数
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create 创建用户
func (r *UserRepository) Create(user *models.UserBasic) error {
	return r.db.Create(user).Error
}

// FindByID 根据ID查找
func (r *UserRepository) FindByID(id uint) (*models.UserBasic, error) {
	var user models.UserBasic
	err := r.db.First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // 返回 nil 表示未找到
	}
	return &user, err
}

// FindByEmail 根据邮箱查找
func (r *UserRepository) FindByEmail(email string) (*models.UserBasic, error) {
	var user models.UserBasic
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

// Update 更新用户
func (r *UserRepository) Update(user *models.UserBasic) error {
	return r.db.Save(user).Error
}

// Delete 删除用户（软删除）
func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&models.UserBasic{}, id).Error
}

// List 用户列表
func (r *UserRepository) List(page, pageSize int) ([]models.UserBasic, int64, error) {
	var users []models.UserBasic
	var total int64

	r.db.Model(&models.UserBasic{}).Count(&total)
	fmt.Printf("%v,%v", page, pageSize)
	offset := (page - 1) * pageSize
	err := r.db.Offset(offset).Limit(pageSize).Find(&users).Error

	return users, total, err
}
