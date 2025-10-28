package service

import (
	"errors"
	"strconv"

	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/request/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response"
	userResponse "github.com/habibiazmi123/ecommerce-fiber-grpc/internal/domain/response/user"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/mapper"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/internal/repository"
	customAuth "github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/auth"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/hashing"
)

type authService struct {
	user    repository.UserRepository
	hashing hashing.Hashing
	mapping mapper.UserMapping
	token   customAuth.TokenManager
}

func NewAuthService(user repository.UserRepository, hashing hashing.Hashing, mapping mapper.UserMapping, token customAuth.TokenManager) *authService {
	return &authService{
		user:    user,
		hashing: hashing,
		mapping: mapping,
		token:   token,
	}
}

func (s *authService) Register(input *auth.RegisterRequest) (*userResponse.UserResponse, error) {
	existingUser, _ := s.user.GetUserByEmail(input.Email)
	if existingUser != nil {
		return nil, errors.New("Email already taken")
	}

	hashing, err := s.hashing.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	input.Password = hashing

	user, err := s.user.Create(input)
	if err != nil {
		return nil, err
	}

	return &userResponse.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		IsStaff:   user.IsStaff,
		CreatedAt: user.CreatedAt.String(),
		UpdatedAt: user.UpdatedAt.String(),
	}, nil
}

func (s *authService) Login(input *auth.LoginRequest) (*response.Token, error) {
	res, err := s.user.GetUserByEmail(input.Email)
	if err != nil {
		return nil, err
	}

	err = s.hashing.ComparePassword(res.Password, input.Password)
	if err != nil {
		return nil, hashing.ErrInvalidCredentials
	}

	accessToken, err := s.createAccessToken(int(res.ID), res.Name, res.Email)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.createRefreshToken(int(res.ID), res.Name, res.Email)
	if err != nil {
		return nil, err
	}

	return &response.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *authService) RefreshToken(input auth.RefreshTokenRequest) (*response.Token, error) {
	res, err := s.token.ValidateToken(input.RefreshToken)
	if err != nil {
		return nil, errors.New("Invalid refresh token")
	}

	id, err := strconv.Atoi(res)
	if err != nil {
		return nil, errors.New("Invalid refresh token")
	}

	user, err := s.user.FindById(uint(id))
	if err != nil {
		return nil, errors.New("Invalid refresh token")
	}

	accessToken, err := s.createAccessToken(int(user.ID), user.Name, user.Email)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.createRefreshToken(int(user.ID), user.Name, user.Email)
	if err != nil {
		return nil, err
	}

	return &response.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *authService) createAccessToken(id int, name string, email string) (string, error) {
	res, err := s.token.NewJwtToken(id, name, email, "access")
	if err != nil {
		return "", err
	}

	return res, nil
}

func (s *authService) createRefreshToken(id int, name string, email string) (string, error) {
	res, err := s.token.NewJwtToken(id, name, email, "refresh")
	if err != nil {
		return "", err
	}

	return res, nil
}
