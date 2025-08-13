package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents a registered user in the system.
type User struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`                              // Unique user ID
	FirstName       string             `bson:"firstname" json:"firstname"`                           // User's first name
	LastName        string             `bson:"lastname" json:"lastname"`                             // User's last name
	Email           string             `bson:"email" json:"email"`                                   // User's email address
	PhoneNo         string             `bson:"phoneno" json:"phoneno"`                               // User's phone number
	Password        string             `bson:"password" json:"-"`                                    // Hashed password (bcrypt, legacy)
	ScramHash       string             `bson:"scram_hash,omitempty" json:"-"`                        // SCRAM hash
	ScramSalt       string             `bson:"scram_salt,omitempty" json:"-"`                        // SCRAM salt
	ScramIterations int                `bson:"scram_iterations,omitempty" json:"-"`                  // SCRAM iterations
	ReferralCode    string             `bson:"referralCode,omitempty" json:"referralCode,omitempty"` // User's unique referral code
	ReferredBy      primitive.ObjectID `bson:"referredBy,omitempty" json:"referredBy,omitempty"`
	Country         string             `bson:"country,omitempty" json:"country,omitempty"`           // Country name
	CountryCode     string             `bson:"countryCode,omitempty" json:"countryCode,omitempty"`   // Country code (e.g., IN, US)
	Avatar          string             `bson:"avatar,omitempty" json:"avatar,omitempty"`             // URL to avatar image
	TelegramLink    string             `bson:"telegramLink,omitempty" json:"telegramLink,omitempty"` // Telegram profile link
	Coins           int                `bson:"coins,omitempty" json:"coins,omitempty"`               // User's coin balance
	Achievements    []string           `bson:"achievements,omitempty" json:"achievements,omitempty"` // List of achievement names
	CreatedAt       time.Time          `bson:"created_at" json:"created_at"`                         // Account creation timestamp
}

// DemoUserID returns a static ObjectID for demo purposes
func DemoUserID() primitive.ObjectID {
	return primitive.NewObjectID()
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`                              // Unique user ID
	FirstName       string             `bson:"firstname" json:"firstname"`                           // User's first name
	LastName        string             `bson:"lastname" json:"lastname"`                             // User's last name
	Email           string             `bson:"email" json:"email"`                                   // User's email address
	PhoneNo         string             `bson:"phoneno" json:"phoneno"`                               // User's phone number
	Password        string             `bson:"password" json:"password"`                             // Hashed password (bcrypt, legacy)
	ScramHash       string             `bson:"scram_hash,omitempty" json:"-"`                        // SCRAM hash
	ScramSalt       string             `bson:"scram_salt,omitempty" json:"-"`                        // SCRAM salt
	ScramIterations int                `bson:"scram_iterations,omitempty" json:"-"`                  // SCRAM iterations
	ReferralCode    string             `bson:"referralCode,omitempty" json:"referralCode,omitempty"` // User's unique referral code
	ReferredBy      string             `bson:"referredBy,omitempty" json:"referredBy,omitempty"`     // Referral code of the user who referred this user
	Country         string             `bson:"country,omitempty" json:"country,omitempty"`           // Country name
	CountryCode     string             `bson:"countryCode,omitempty" json:"countryCode,omitempty"`   // Country code (e.g., IN, US)
	CreatedAt       time.Time          `bson:"created_at" json:"created_at"`                         // Account creation timestamp
}

type UpdateProfileRequest struct {
	FirstName    string `json:"firstName" binding:"required"`
	LastName     string `json:"lastName" binding:"required"`
	PhoneNo      string `json:"phoneNo" binding:"required"`
	TelegramLink string `json:"telegramLink" binding:"required"`
	Avatar       string `json:"avatar"`
}
