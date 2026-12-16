package auth

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

type TokenService struct {
	secret       []byte
	expiration   time.Duration
	cookieSecure bool
}

func NewTokenService(secret string, expiration time.Duration, cookieSecure bool) (*TokenService, error) {
	if secret == "" {
		return nil, errors.New("JWT secret must not be empty")
	}
	if expiration <= 0 {
		return nil, errors.New("JWT expiration must be greater than zero")
	}
	return &TokenService{
		secret:       []byte(secret),
		expiration:   expiration,
		cookieSecure: cookieSecure,
	}, nil
}

func (s *TokenService) Sign(userID string) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(s.expiration)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"iat":     now.Unix(),
		"exp":     expiresAt.Unix(),
	})
	value, err := token.SignedString(s.secret)
	return value, expiresAt, err
}

func (s *TokenService) Parse(value string) (string, error) {
	token, err := jwt.Parse(value, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("invalid signing method")
		}
		return s.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || token == nil || !token.Valid {
		return "", errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("invalid token claims")
	}
	userID, ok := claims["user_id"].(string)
	if !ok || userID == "" {
		return "", errors.New("invalid token subject")
	}
	return userID, nil
}

func (s *TokenService) SetCookie(c fiber.Ctx, value string, expiresAt time.Time) {
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    value,
		Path:     "/",
		HTTPOnly: true,
		Secure:   s.cookieSecure,
		SameSite: "lax",
		Expires:  expiresAt,
	})
}

func (s *TokenService) ClearCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
		Secure:   s.cookieSecure,
		SameSite: "lax",
		Expires:  time.Now().Add(-time.Hour),
	})
}
