package services

import (
	"context"
	"errors"
	"go_web_test/kafkawares"
	"go_web_test/models"
	"go_web_test/repositories"

	"golang.org/x/crypto/bcrypt"
)

// UserService 业务逻辑层
type UserService struct {
	userRepo *repositories.UserRepository
	producer *kafkawares.Producer
}

// NewUserService 构造函数
func NewUserService(userRepo *repositories.UserRepository, producer *kafkawares.Producer) *UserService {
	return &UserService{userRepo: userRepo, producer: producer}
}

// CreateUserInput 创建用户的输入参数
type CreateUserInput struct {
	Name     string
	Email    string
	Password string
}

func (s *UserService) SendSomethings(ctx context.Context, topic string, key []byte, value CreateUserInput) {
	s.producer.Publish(ctx, topic, key, value)
}

// CreateUser 创建用户的业务逻辑
func (s *UserService) CreateUser(input CreateUserInput) (*models.UserBasic, error) {
	// 1. 验证输入
	if input.Name == "" {
		return nil, errors.New("用户名不能为空")
	}

	// 2. 检查邮箱是否已存在
	existingUser, _ := s.userRepo.FindByEmail(input.Email)
	if existingUser != nil {
		return nil, errors.New("邮箱已被注册")
	}

	// 3. 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 4. 创建用户对象
	user := &models.UserBasic{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	// 5. 保存到数据库
	err = s.userRepo.Create(user)
	return user, err
}

// UpdateUserInput 更新用户输入
type UpdateUserInput struct {
	ID   uint
	Name string
	Age  int
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(input UpdateUserInput) (*models.UserBasic, error) {
	// 1. 查找用户
	user, err := s.userRepo.FindByID(input.ID)
	if err != nil || user == nil {
		return nil, errors.New("用户不存在")
	}

	// 2. 更新字段
	if input.Name != "" {
		user.Name = input.Name
	}

	// 3. 保存
	err = s.userRepo.Update(user)
	return user, err
}

type SearchUserInput struct {
	Page     int    `json:"page" validate:"required,min=1,max=50"`
	PageSize int    `json:"pageSize" validate:"required,min=1,max=50"`
	Name     string `json:"name"`
}

func (s *UserService) SearchUser(input SearchUserInput) ([]models.UserBasic, int64, error) {

	// 1. 查找用户
	users, total, err := s.userRepo.List(input.Page, input.PageSize)
	if err != nil || users == nil {
		return nil, 0, errors.New("用户不存在")
	}

	return users, total, err
}

func (s *UserService) GetUserByID(id uint) (*models.UserBasic, error) {

	// 1. 查找用户
	user, err := s.userRepo.FindByID(id)
	if err != nil || user == nil {
		return nil, errors.New("用户不存在")
	}

	return user, err
}
