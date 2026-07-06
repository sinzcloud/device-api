package service

import (
	"time"
	"github.com/golang-jwt/jwt/v5"
	"device-api/config"
)

type Claims struct {
	User string
	jwt.RegisteredClaims
}

func Login(user string) (string, error) {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		User: user,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 2)),
		},
	})

	return token.SignedString([]byte(config.Cfg.JWT.Secret))
}
