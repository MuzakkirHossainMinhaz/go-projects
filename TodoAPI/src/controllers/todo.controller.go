package controllers

import (
	"TodoAPI/src/config"
	"TodoAPI/src/httpx"
	"TodoAPI/src/models"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type todoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type todoUpdateRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

func authenticatedUserID(c fiber.Ctx) (string, bool) {
	userID, ok := c.Locals("userId").(string)
	return userID, ok && userID != ""
}

func parseTodoID(c fiber.Ctx) (primitive.ObjectID, error) {
	todoID, err := primitive.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return primitive.NilObjectID, httpx.BadRequest(c, "Invalid todo ID")
	}
	return todoID, nil
}

func validateTodoRequest(title, description string) (string, string, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	if title == "" {
		return "", "", errors.New("title is required")
	}
	if len(title) > 200 {
		return "", "", errors.New("title must be 200 characters or fewer")
	}
	if len(description) > 1000 {
		return "", "", errors.New("description must be 1000 characters or fewer")
	}
	return title, description, nil
}

func todoCollection(c fiber.Ctx) (*mongo.Collection, error) {
	collection := config.GetCollection("todos")
	if collection == nil {
		return nil, httpx.InternalServerError(c, "Database is unavailable")
	}
	return collection, nil
}

func CreateTodo(c fiber.Ctx) error {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return httpx.Unauthorized(c, "Unauthorized")
	}

	var req todoRequest
	if err := httpx.Bind(c, &req); err != nil {
		return err
	}

	title, description, err := validateTodoRequest(req.Title, req.Description)
	if err != nil {
		return httpx.BadRequest(c, err.Error())
	}

	now := time.Now()
	todo := bson.M{
		"_id":         primitive.NewObjectID(),
		"title":       title,
		"description": description,
		"status":      models.Pending,
		"userId":      userID,
		"createdAt":   now,
		"updatedAt":   now,
	}

	collection, responseErr := todoCollection(c)
	if responseErr != nil {
		return responseErr
	}
	if _, err := collection.InsertOne(c.Context(), todo); err != nil {
		return httpx.InternalServerError(c, "Failed to create todo item")
	}

	return httpx.Success(c, fiber.StatusCreated, "Todo item created successfully", todo)
}

func GetTodos(c fiber.Ctx) error {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return httpx.Unauthorized(c, "Unauthorized")
	}

	limit := int64(100)
	if value := c.Query("limit"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 32)
		if err != nil || parsed < 1 {
			return httpx.BadRequest(c, "limit must be a positive integer")
		}
		if parsed > 100 {
			parsed = 100
		}
		limit = parsed
	}

	collection, responseErr := todoCollection(c)
	if responseErr != nil {
		return responseErr
	}

	cursor, err := collection.Find(
		c.Context(),
		bson.M{"userId": userID},
		options.Find().
			SetLimit(limit).
			SetSort(bson.D{{Key: "_id", Value: -1}}),
	)
	if err != nil {
		return httpx.InternalServerError(c, "Failed to retrieve todo items")
	}
	defer cursor.Close(c.Context())

	var todoList []bson.M
	if err := cursor.All(c.Context(), &todoList); err != nil {
		return httpx.InternalServerError(c, "Failed to parse todo items")
	}
	if todoList == nil {
		todoList = []bson.M{}
	}

	return httpx.Success(c, fiber.StatusOK, "Todo items retrieved successfully", todoList)
}

func UpdateTodo(c fiber.Ctx) error {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return httpx.Unauthorized(c, "Unauthorized")
	}

	todoID, responseErr := parseTodoID(c)
	if responseErr != nil {
		return responseErr
	}

	var req todoUpdateRequest
	if err := httpx.Bind(c, &req); err != nil {
		return err
	}

	fields := bson.M{}
	if req.Title != nil {
		title, _, err := validateTodoRequest(*req.Title, "")
		if err != nil {
			return httpx.BadRequest(c, err.Error())
		}
		fields["title"] = title
	}
	if req.Description != nil {
		description := strings.TrimSpace(*req.Description)
		if len(description) > 1000 {
			return httpx.BadRequest(c, "description must be 1000 characters or fewer")
		}
		fields["description"] = description
	}
	if len(fields) == 0 {
		return httpx.BadRequest(c, "No fields provided for update")
	}
	fields["updatedAt"] = time.Now()

	collection, responseErr := todoCollection(c)
	if responseErr != nil {
		return responseErr
	}

	var updatedTodo bson.M
	err := collection.FindOneAndUpdate(
		c.Context(),
		bson.M{"_id": todoID, "userId": userID},
		bson.M{"$set": fields},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&updatedTodo)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return httpx.NotFound(c, "Todo item not found")
	}
	if err != nil {
		return httpx.InternalServerError(c, "Failed to update todo item")
	}

	return httpx.Success(c, fiber.StatusOK, "Todo item updated successfully", updatedTodo)
}

func UpdateTodoStatus(c fiber.Ctx) error {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return httpx.Unauthorized(c, "Unauthorized")
	}

	todoID, responseErr := parseTodoID(c)
	if responseErr != nil {
		return responseErr
	}

	pipeline := mongo.Pipeline{
		{
			{Key: "$set", Value: bson.M{
				"status": bson.M{
					"$switch": bson.M{
						"branches": bson.A{
							bson.M{"case": bson.M{"$eq": bson.A{"$status", "pending"}}, "then": "completed"},
							bson.M{"case": bson.M{"$eq": bson.A{"$status", "completed"}}, "then": "pending"},
						},
						"default": "pending",
					},
				},
				"updatedAt": time.Now(),
			}},
		},
	}

	collection, responseErr := todoCollection(c)
	if responseErr != nil {
		return responseErr
	}

	var updatedTodo bson.M
	err := collection.FindOneAndUpdate(
		c.Context(),
		bson.M{"_id": todoID, "userId": userID},
		pipeline,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&updatedTodo)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return httpx.NotFound(c, "Todo item not found")
	}
	if err != nil {
		return httpx.InternalServerError(c, "Failed to update todo status")
	}

	return httpx.Success(c, fiber.StatusOK, "Todo status updated successfully", updatedTodo)
}

func DeleteTodo(c fiber.Ctx) error {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return httpx.Unauthorized(c, "Unauthorized")
	}

	todoID, responseErr := parseTodoID(c)
	if responseErr != nil {
		return responseErr
	}

	collection, responseErr := todoCollection(c)
	if responseErr != nil {
		return responseErr
	}

	result, err := collection.DeleteOne(
		c.Context(),
		bson.M{"_id": todoID, "userId": userID},
	)
	if err != nil {
		return httpx.InternalServerError(c, "Failed to delete todo item")
	}
	if result.DeletedCount == 0 {
		return httpx.NotFound(c, "Todo item not found")
	}

	return httpx.Success(c, fiber.StatusOK, "Todo item deleted successfully", nil)
}
