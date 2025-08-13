package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ReferralStatus string

const (
	StatusPending   ReferralStatus = "pending"
	StatusCompleted ReferralStatus = "completed"
	StatusRejected  ReferralStatus = "rejected"
)

type Referral struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ReferrerID  primitive.ObjectID `bson:"referrerId" json:"referrerId"`
	RefereeID   primitive.ObjectID `bson:"refereeId" json:"refereeId"`
	Status      ReferralStatus     `bson:"status" json:"status"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
	CompletedAt *time.Time         `bson:"completedAt,omitempty" json:"completedAt,omitempty"`
}

type ReferralTree struct {
	UserID      primitive.ObjectID `bson:"userId" json:"userId"`
	Name        string             `bson:"name" json:"name"`
	Email       string             `bson:"email" json:"email"`
	DirectCount int                `bson:"directCount" json:"directCount"`
	Children    []*ReferralTree    `bson:"children" json:"children"`
	Level       int                `bson:"level" json:"level"`
	Status      ReferralStatus     `bson:"status,omitempty" json:"status,omitempty"`
	ReferredAt  time.Time          `bson:"referredAt,omitempty" json:"referredAt,omitempty"`
}

type ReferralNode struct {
	UserID     primitive.ObjectID `bson:"userId" json:"userId"`
	Name       string             `bson:"name" json:"name"`
	Email      string             `bson:"email" json:"email"`
	Level      int                `bson:"level" json:"level"`
	ReferredAt time.Time          `bson:"referredAt" json:"referredAt"`
	Status     ReferralStatus     `bson:"status" json:"status"`
}

type ReferralStats struct {
	UserID         primitive.ObjectID `bson:"userId" json:"userId"`
	DirectCount    int                `bson:"directCount" json:"directCount"`
	IndirectCount  int                `bson:"indirectCount" json:"indirectCount"`
	PendingCount   int                `bson:"pendingCount" json:"pendingCount"`
	CompletedCount int                `bson:"completedCount" json:"completedCount"`
	LastUpdated    time.Time          `bson:"lastUpdated" json:"lastUpdated"`
}

type ReferralResponse struct {
	DirectCount   int    `json:"directCount"`
	IndirectCount int    `json:"indirectCount"`
	ReferralCode  string `json:"referralCode" bson:"referralCode"`
}

type InviteLink struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID      primitive.ObjectID `bson:"userId" json:"userId"`
	Token       string             `bson:"token" json:"token"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
	ExpiresAt   time.Time          `bson:"expiresAt" json:"expiresAt"`
	IsActive    bool               `bson:"isActive" json:"isActive"`
	MaxUses     int                `bson:"maxUses,omitempty" json:"maxUses,omitempty"`
	CurrentUses int                `bson:"currentUses" json:"currentUses"`
}
