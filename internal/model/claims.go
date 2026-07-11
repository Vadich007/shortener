package model

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// TokenExp — срок действия JWT-токена аутентификации.
const TokenExp = time.Hour * 24

// CookieName — имя HTTP-куки, в которой хранится JWT-токен.
const CookieName = "auth_token"

// Claims расширяет jwt.RegisteredClaims полем UserID для идентификации пользователя.
type Claims struct {
	jwt.RegisteredClaims
	UserID int `json:"user_id"`
}

// BuildJWTString создаёт и подписывает JWT-токен для заданного пользователя.
func BuildJWTString(userID int, secretKey string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(TokenExp)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		UserID: userID,
	})

	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// GetUserID разбирает подписанный JWT-токен и возвращает хранящийся в нём UserID.
func GetUserID(tokenString, secretKey string) (int, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(secretKey), nil
	})

	if err != nil {
		return -1, err
	}

	if !token.Valid {
		return -1, fmt.Errorf("token is not valid")
	}

	return claims.UserID, nil
}

// GenerateUserID возвращает новый уникальный идентификатор пользователя на основе
// текущего времени в наносекундах.
func GenerateUserID() int {
	return int(time.Now().UnixNano())
}
