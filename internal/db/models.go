package db

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserModel struct {
	ID bson.ObjectID `bson:"_id,omitempty"`

	Email    string `bson:"email"`
	Username string `bson:"username"`
	Phone    string `bson:"phone"`

	University string `bson:"university"`
	Semester   int    `bson:"semester"`

	CreatedAt time.Time `bson:"created_at"`
}

type Group struct {
	ID         bson.ObjectID   `bson:"_id,omitempty"`
	Name       string          `bson:"name"`
	SecretCode string          `bson:"secret_code"`
	Leader     bson.ObjectID   `bson:"leader"`
	Members    []bson.ObjectID `bson:"members"`
	File       string          `bson:"file,omitempty"`
	Paid       bool            `bson:"paid"`
	Selected   bool            `bson:"selected"`
	CreatedAt  time.Time       `bson:"created_at"`
}
