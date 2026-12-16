package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TodoStatus string

const (
	Pending   TodoStatus = "pending"
	Completed TodoStatus = "completed"
)

type Todo struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Title       string             `json:"title" bson:"title"`
	Description string             `json:"description" bson:"description"`
	Status      TodoStatus         `json:"status" bson:"status"`
	UserID      string             `json:"-" bson:"userId"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
}
