package controllers

import (
	"TodoAPI/src/auth"
	"TodoAPI/src/config"
	"TodoAPI/src/httpx"
	"TodoAPI/src/models"
	"errors"
	"net/mail"
	"strings"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func normalizeEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func validateRegisterRequest(req registerRequest) error {
	req.Username = strings.TrimSpace(req.Username)
	req.Email = normalizeEmail(req.Email)

	if len(req.Username) < 3 || len(req.Username) > 30 {
		return errors.New("username must be between 3 and 30 characters")
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		return errors.New("password must be between 8 and 72 characters")
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		return errors.New("email is invalid")
	}
	return nil
}

func validateLoginRequest(req loginRequest) error {
	req.Email = normalizeEmail(req.Email)
	if req.Email == "" || req.Password == "" {
		return errors.New("email and password are required")
	}
	return nil
}

func usersCollection(c fiber.Ctx) (*mongo.Collection, error) {
	collection := config.GetCollection("users")
	if collection == nil {
		return nil, httpx.InternalServerError(c, "Database is unavailable")
	}
	return collection, nil
}

func RegisterUser(c fiber.Ctx) error {
	var req registerRequest
	if err := httpx.Bind(c, &req); err != nil {
		return err
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Email = normalizeEmail(req.Email)
	if err := validateRegisterRequest(req); err != nil {
		return httpx.BadRequest(c, err.Error())
	}

	collection, err := usersCollection(c)
	if err != nil {
		return err
	}

	var existingUser models.User
	err = collection.FindOne(c.Context(), bson.M{
		"$or": bson.A{
			bson.M{"email": req.Email},
			bson.M{"username": req.Username},
		},
	}).Decode(&existingUser)
	if err == nil {
		return httpx.Conflict(c, "User with this email or username already exists")
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return httpx.InternalServerError(c, "Database error")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return httpx.InternalServerError(c, "Error occurred while hashing password")
	}

	userDoc := bson.M{
		"username": req.Username,
		"email":    req.Email,
		"password": string(hashedPassword),
		"todos":    []primitive.ObjectID{},
	}

	if _, err = collection.InsertOne(c.Context(), userDoc); err != nil {
		var writeException mongo.WriteException
		if errors.As(err, &writeException) {
			return httpx.Conflict(c, "User with this email or username already exists")
		}
		return httpx.InternalServerError(c, "Error occurred while creating user")
	}

	return httpx.Success(c, fiber.StatusCreated, "User registered successfully", fiber.Map{
		"username": req.Username,
		"email":    req.Email,
	})
}

func LoginUser(tokenService *auth.TokenService) fiber.Handler {
	return func(c fiber.Ctx) error {
		var req loginRequest
		if err := httpx.Bind(c, &req); err != nil {
			return err
		}

		req.Email = normalizeEmail(req.Email)
		if err := validateLoginRequest(req); err != nil {
			return httpx.BadRequest(c, err.Error())
		}

		collection, err := usersCollection(c)
		if err != nil {
			return err
		}

		var user models.User
		err = collection.FindOne(c.Context(), bson.M{"email": req.Email}).Decode(&user)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return httpx.Unauthorized(c, "Invalid email or password")
		}
		if err != nil {
			return httpx.InternalServerError(c, "Database error")
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
			return httpx.Unauthorized(c, "Invalid email or password")
		}

		tokenString, expiresAt, err := tokenService.Sign(user.ID.Hex())
		if err != nil {
			return httpx.InternalServerError(c, "Error occurred while generating token")
		}
		tokenService.SetCookie(c, tokenString, expiresAt)

		return httpx.Success(c, fiber.StatusOK, "User logged in successfully", nil)
	}
}

func LogoutUser(tokenService *auth.TokenService) fiber.Handler {
	return func(c fiber.Ctx) error {
		tokenService.ClearCookie(c)
		return httpx.Success(c, fiber.StatusOK, "User logged out successfully", nil)
	}
}
