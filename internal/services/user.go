package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"install-platform/internal/database"
	"install-platform/internal/models"

	"go.mongodb.org/mongo-driver/mongo"
)

// UserService handles user-related business logic
type UserService struct {
	mongoDB *database.MongoDB
}

// NewUserService creates a new UserService
func NewUserService(mongoDB *database.MongoDB) *UserService {
	return &UserService{
		mongoDB: mongoDB,
	}
}

// hashPassword hashes the password using SHA256
func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

// ValidateUser validates user credentials
func (s *UserService) ValidateUser(username, password string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := s.mongoDB.FindUserByUsername(ctx, username)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err
	}

	// 检查用户状态
	if user.Status != "active" {
		return nil, errors.New("用户已被禁用")
	}

	// 验证密码
	hashedPassword := hashPassword(password)
	if user.Password != hashedPassword {
		return nil, errors.New("用户名或密码错误")
	}

	return user, nil
}

// CreateUser creates a new user
func (s *UserService) CreateUser(username, password, email, role string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 检查用户名是否已存在
	existingUser, _ := s.mongoDB.FindUserByUsername(ctx, username)
	if existingUser != nil {
		return nil, errors.New("用户名已存在")
	}

	// 默认角色为 viewer
	if role == "" {
		role = models.RoleViewer
	}

	// 验证角色有效性
	if role != models.RoleAdmin && role != models.RoleOperator && role != models.RoleViewer {
		return nil, errors.New("无效的角色")
	}

	user := &models.User{
		Username: username,
		Password: hashPassword(password),
		Email:    email,
		Role:     role,
		Status:   "active",
	}

	if err := s.mongoDB.InsertUser(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetUsers returns all users
func (s *UserService) GetUsers() ([]models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return s.mongoDB.FindUsers(ctx)
}

// GetUser returns a single user by ID
func (s *UserService) GetUser(id string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return s.mongoDB.FindUserByID(ctx, id)
}

// UpdateUser updates user information
func (s *UserService) UpdateUser(id string, updateData map[string]interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 如果更新密码，需要加密
	if password, ok := updateData["password"].(string); ok && password != "" {
		updateData["password"] = hashPassword(password)
	}

	// 验证角色有效性
	if role, ok := updateData["role"].(string); ok && role != "" {
		if role != models.RoleAdmin && role != models.RoleOperator && role != models.RoleViewer {
			return errors.New("无效的角色")
		}
	}

	return s.mongoDB.UpdateUser(ctx, id, updateData)
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return s.mongoDB.DeleteUser(ctx, id)
}

// EnsureDefaultAdmin ensures a default admin user exists
func (s *UserService) EnsureDefaultAdmin() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 检查是否有任何用户存在
	count, err := s.mongoDB.CountUsers(ctx)
	if err != nil {
		return err
	}

	// 如果没有用户，创建默认管理员
	if count == 0 {
		_, err := s.CreateUser("admin", "admin123", "admin@example.com", models.RoleAdmin)
		if err != nil {
			return err
		}
	}

	return nil
}

// HasPermission checks if a user has the required permission level
func (s *UserService) HasPermission(userRole, requiredRole string) bool {
	roleLevel := map[string]int{
		models.RoleAdmin:    3,
		models.RoleOperator: 2,
		models.RoleViewer:   1,
	}

	userLevel, ok1 := roleLevel[userRole]
	requiredLevel, ok2 := roleLevel[requiredRole]

	if !ok1 || !ok2 {
		return false
	}

	return userLevel >= requiredLevel
}

// GetAvailableRoles returns all available roles
func (s *UserService) GetAvailableRoles() []map[string]string {
	return []map[string]string{
		{"value": models.RoleAdmin, "label": "管理员", "description": "拥有全部权限"},
		{"value": models.RoleOperator, "label": "操作员", "description": "可执行构建、安装等操作"},
		{"value": models.RoleViewer, "label": "观察者", "description": "只读权限"},
	}
}
