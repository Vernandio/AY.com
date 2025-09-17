package utils

import (
	"fmt"
	"os"
	"time"

	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/model"
	"github.com/golang-jwt/jwt/v4"
)

func GenerateJWT(user *model.User, tokenType string) (string, error) {
    var expirationTime time.Time

    if tokenType == "access" {
        expirationTime = time.Now().Add(1 * time.Hour)
    } else if tokenType == "refresh" {
        expirationTime = time.Now().Add(7 * 24 * time.Hour)
    } else {
        return "", fmt.Errorf("invalid token type")
    }

    claims := &jwt.StandardClaims{
        ExpiresAt: expirationTime.Unix(),
        Issuer:    "AY.com",
        Subject:   user.ID, 
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

    tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET_KEY")))
    if err != nil {
        return "", err
    }

    return tokenString, nil
}

func DecodeJWT(tokenString string) (*jwt.RegisteredClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(os.Getenv("JWT_SECRET_KEY")), nil
	})
	if err != nil {
		if err == jwt.ErrTokenExpired{
			return nil, fmt.Errorf("token expired")
		}
	}

	if claims, ok := token.Claims.(*jwt.RegisteredClaims); ok && token.Valid {
		return claims, nil
	} else {
		return nil, fmt.Errorf("invalid token")
	}
}

func GenerateAccessTokenFromRefreshToken(refreshToken string) (string, error) {
	claims, err := DecodeJWT(refreshToken)
	if err != nil {
		return "", fmt.Errorf("invalid or expired refresh token")
	}

	if claims.Issuer != "AY.com" {
		return "", fmt.Errorf("invalid token issuer")
	}

	userID := claims.Subject

	user := &model.User{
		ID: userID,
	}

	accessToken, err := GenerateJWT(user, "access")
	if err != nil {
		return "", fmt.Errorf("failed to generate access token: %v", err)
	}

	return accessToken, nil
}
