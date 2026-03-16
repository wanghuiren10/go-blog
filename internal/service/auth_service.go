package service

import (
	"errors"
	"go-blog/internal/domain"
	"go-blog/internal/dto"
	"go-blog/internal/repository"
	"go-blog/pkg/jwt"

	"gorm.io/gorm"
)

// AuthService 认证服务接口
type AuthService interface {
	Register(req *dto.RegisterRequest) (*dto.UserInfo, error)
	Login(req *dto.LoginRequest) (*dto.LoginResponse, error)
	GetUserInfo(userID uint) (*dto.UserInfo, error)
}

// authService 认证服务实现
type authService struct {
	userRepo  repository.UserRepository
	jwtSecret string
	jwtExpire int
}

// NewAuthService 创建认证服务
func NewAuthService(userRepo repository.UserRepository, jwtSecret string, jwtExpire int) AuthService {
	return &authService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpire: jwtExpire,
	}
}

// Register 用户注册
func (s *authService) Register(req *dto.RegisterRequest) (*dto.UserInfo, error) {
	// 检查用户名是否存在
	if _, err := s.userRepo.FindByUsername(req.Username); err == nil {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否存在
	if _, err := s.userRepo.FindByEmail(req.Email); err == nil {
		return nil, errors.New("邮箱已存在")
	}

	// 创建用户
	user := &domain.User{
		Username: req.Username,
		Email:    req.Email,
		Nickname: req.Nickname,
	}

	// 设置密码
	if err := user.SetPassword(req.Password); err != nil {
		return nil, errors.New("密码加密失败")
	}

	// 保存用户
	if err := s.userRepo.Create(user); err != nil {
		return nil, errors.New("创建用户失败")
	}

	// 返回用户信息
	return &dto.UserInfo{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Nickname:  user.Nickname,
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// Login 用户登录
func (s *authService) Login(req *dto.LoginRequest) (*dto.LoginResponse, error) {
	// 查找用户
	user, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err
	}

	// 验证密码
	if !user.CheckPassword(req.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	// 生成JWT令牌
	token, err := jwt.Generate(user.ID, user.Username, s.jwtSecret, s.jwtExpire)
	if err != nil {
		return nil, errors.New("生成令牌失败")
	}

	// 返回登录响应
	return &dto.LoginResponse{
		Token: token,
		User: &dto.UserInfo{
			ID:        user.ID,
			Username:  user.Username,
			Email:     user.Email,
			Nickname:  user.Nickname,
			Avatar:    user.Avatar,
			CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		},
	}, nil
}

// GetUserInfo 获取用户信息
func (s *authService) GetUserInfo(userID uint) (*dto.UserInfo, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}

	return &dto.UserInfo{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Nickname:  user.Nickname,
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}
