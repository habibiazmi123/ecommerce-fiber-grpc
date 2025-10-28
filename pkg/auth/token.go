package auth

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/habibiazmi123/ecommerce-fiber-grpc/pkg/logger"
	"go.uber.org/zap"
)

type JwtCustomClaims struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	jwt.RegisteredClaims
}

type TokenManager interface {
	NewJwtToken(id int, Name string, Email string, audience string) (string, error)
	ValidateToken(accessToken string) (string, error)
}

type Manager struct {
	signingKey string
}

func NewManager(signingKey string) (*Manager, error) {
	if signingKey == "" {
		return nil, errors.New("Empty signing key")
	}

	return &Manager{signingKey: signingKey}, nil
}

func (m *Manager) NewJwtToken(id int, Name string, Email string, audience string) (string, error) {
	nowTime := time.Now()
	expireTime := nowTime.Add(12 * time.Hour)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, JwtCustomClaims{
		Name,
		Email,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireTime),
			Issuer:    strconv.Itoa(int(nowTime.Unix())),
			Subject:   strconv.Itoa(id),
			Audience:  []string{audience},
		},
	})

	return token.SignedString([]byte(m.signingKey))
}

func (m *Manager) ValidateToken(accessToken string) (string, error) {
	token, err := jwt.Parse(accessToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}

		return []byte(m.signingKey), nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", errors.New("Invalid token")
	}

	subject, ok := claims["sub"].(string)
	if !ok {
		return "", errors.New("Subject claims not found or not as string")
	}

	logger.Info("Subject: ", zap.String("ID", subject))

	return subject, nil
}
