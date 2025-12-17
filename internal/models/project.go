package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type APIKey struct {
	Name         string    `bson:"name" json:"name"`
	EncryptedKey string    `bson:"encryptedKey" json:"-"`
	IV           string    `bson:"iv" json:"-"`
	AuthTag      string    `bson:"authTag" json:"-"`
	CreatedAt    time.Time `bson:"createdAt" json:"createdAt"`
}

type Project struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Project   string             `bson:"projectName" json:"projectName"`
	UserID    primitive.ObjectID `bson:"user" json:"user"`
	APIKeys   []APIKey            `bson:"apikeys" json:"apikeys"`
	CreatedAt time.Time           `bson:"createdAt"`
}
