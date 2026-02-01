package service

import (
	"errors"
	"note-service/internal/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid token")

type Claims struct {
	UserID int       `json:"user_id"`
	Exp    time.Time `json:"exp"`
	jwt.RegisteredClaims
}

type AuthService interface {
	GenerateToken(userID int) (string, error)
	ParseToken(tokenString string) (int, error)
}

type authService struct {
	secret []byte
	ttl    time.Duration
}

func NewAuthService(cfg config.JWTConfig) AuthService {
	return &authService{
		secret: []byte(cfg.Secret),
		ttl:    cfg.Ttl,
	}
}

func (s *authService) GenerateToken(userID int) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(s.ttl),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(s.secret)
	if err != nil {
		return "", ErrInternal
	}

	return signedToken, nil

}

func (s *authService) ParseToken(tokenString string) (int, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Проверка алгоритма
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(s.secret), nil
	})
	if err != nil || !token.Valid {
		return 0, ErrInvalidToken
	}

	// Проверка exp
	if claims.ExpiresAt != nil && time.Now().After(claims.ExpiresAt.Time) {
		return 0, ErrInvalidToken
	}

	return claims.UserID, nil
}
