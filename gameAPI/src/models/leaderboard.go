package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type UserSummary struct {
	ID        primitive.ObjectID `json:"id" bson:"_id"`
	FirstName string             `bson:"firstname" json:"firstname"` // User's first name
	LastName  string             `bson:"lastname" json:"lastname"`
	FullName  string             `bson:"-" json:"fullName,omitempty"`
	Avatar    string             `json:"avatar,omitempty" bson:"avatar,omitempty"`
	Coins     int                `json:"coins" bson:"coins"`
	Rank      int                `json:"rank" bson:"-"`
}

type UserRankInfo struct {
	ID        primitive.ObjectID `json:"id" bson:"_id"`
	FirstName string             `bson:"firstname" json:"firstname"` // User's first name
	LastName  string             `bson:"lastname" json:"lastname"`
	FullName  string             `bson:"-" json:"fullName,omitempty"`
	Avatar    string             `json:"avatar,omitempty" bson:"avatar,omitempty"`
	Coins     int                `json:"coins" bson:"coins"`
	Rank      int                `json:"rank" bson:"-"`
}

