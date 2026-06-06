package services

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/logaggr/config"
	"github.com/logaggr/database"
	"github.com/logaggr/models"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	cfg *config.Config
}

func NewAuthService(cfg *config.Config) *AuthService {
	return &AuthService{cfg: cfg}
}

func (s *AuthService) Login(req *models.LoginRequest) (string, *models.User, error) {
	var user models.User
	err := database.DB.QueryRow(
		"SELECT id, username, password, role, created_at FROM users WHERE username = ?",
		req.Username,
	).Scan(&user.ID, &user.Username, &user.Password, &user.Role, &user.CreatedAt)

	if err != nil {
		return "", nil, errors.New("用户名或密码错误")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return "", nil, errors.New("用户名或密码错误")
	}

	token, err := s.generateToken(&user)
	if err != nil {
		return "", nil, errors.New("生成令牌失败")
	}

	return token, &user, nil
}

func (s *AuthService) Register(req *models.RegisterRequest) (*models.User, error) {
	var exists int
	database.DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", req.Username).Scan(&exists)
	if exists > 0 {
		return nil, errors.New("用户名已存在")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}

	role := req.Role
	if role == "" {
		role = "user"
	}

	result, err := database.DB.Exec(
		"INSERT INTO users (username, password, role, created_at) VALUES (?, ?, ?, ?)",
		req.Username, string(hashedPassword), role, time.Now(),
	)
	if err != nil {
		return nil, errors.New("创建用户失败")
	}

	id, _ := result.LastInsertId()

	return &models.User{
		ID:        id,
		Username:  req.Username,
		Role:      role,
		CreatedAt: time.Now(),
	}, nil
}

func (s *AuthService) GetUserByID(id int64) (*models.User, error) {
	var user models.User
	err := database.DB.QueryRow(
		"SELECT id, username, role, created_at FROM users WHERE id = ?", id,
	).Scan(&user.ID, &user.Username, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *AuthService) generateToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"role":     user.Role,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}