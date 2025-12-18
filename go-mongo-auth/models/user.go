package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents a user in the database
// This struct matches the MongoDB document structure
type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email     string             `bson:"email" json:"email"`
	Password  string             `bson:"password" json:"-"` // "-" means don't include in JSON
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

// UserCollection returns the name of the MongoDB collection
func UserCollection() string {
	return "users"
}
