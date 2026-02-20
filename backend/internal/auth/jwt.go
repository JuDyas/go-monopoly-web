package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JwtManager struct {
	secret     []byte
	expiration time.Duration
}

func NewJwtManager(secret string, expiration time.Duration) *JwtManager {
	return &JwtManager{
		secret:     []byte(secret),
		expiration: expiration,
	}
}

type Claims struct {
	UserId   int
	Username string
	jwt.RegisteredClaims
}

func (m *JwtManager) Generate(userId int, username string) (string, error) {
	claims := Claims{
		UserId:   userId,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

func (m *JwtManager) Verify(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return m.secret, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, err
	}

	return claims, nil
}
