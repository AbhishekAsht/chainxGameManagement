package repository

import (
	"context"
	"errors"
	"gameAPI/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByReferralCode(ctx context.Context, code string) (*models.User, error)
	SetReferredBy(ctx context.Context, userID, referrerID primitive.ObjectID) error
	Update(ctx context.Context, userID primitive.ObjectID, update bson.M) error
	FindByID(ctx context.Context, userID primitive.ObjectID) (*models.User, error)
	FindByFullName(ctx context.Context, firstName, lastName string) (*models.User, error)
	FindByAvatar(ctx context.Context, avatar string) (*models.User, error)
	StoreResetToken(ctx context.Context, token *models.PasswordResetToken) error
	FindResetToken(ctx context.Context, token string) (*models.PasswordResetToken, error)
	MarkResetTokenUsed(ctx context.Context, token string) error
}

type userRepository struct {
	collection *mongo.Collection
	db         *mongo.Database
}

func NewUserRepository(db *mongo.Database) UserRepository {
	repo := &userRepository{
		collection: db.Collection("users"),
		db:         db,
	}

	return repo
}

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	_, err := r.collection.InsertOne(ctx, user)
	if err != nil {
		var mongoErr mongo.WriteException
		if errors.As(err, &mongoErr) {
			for _, writeErr := range mongoErr.WriteErrors {
				if writeErr.Code == 11000 { // Duplicate key error
					return errors.New("user already exists")
				}
			}
		}
		return err
	}
	return nil
}

func (r *userRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, mongo.ErrNoDocuments
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, mongo.ErrNoDocuments
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByReferralCode(ctx context.Context, code string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(ctx, bson.M{"referralCode": code}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, mongo.ErrNoDocuments
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByFullName(ctx context.Context, firstName, lastName string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(ctx, bson.M{
		"firstName": firstName,
		"lastName":  lastName,
	}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, mongo.ErrNoDocuments
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByAvatar(ctx context.Context, avatar string) (*models.User, error) {
	var user models.User
	err := r.collection.FindOne(ctx, bson.M{"avatar": avatar}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, mongo.ErrNoDocuments
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) SetReferredBy(ctx context.Context, userID, referrerID primitive.ObjectID) error {
	result, err := r.collection.UpdateByID(
		ctx,
		userID,
		bson.M{"$set": bson.M{"referredBy": referrerID}},
	)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func (r *userRepository) Update(ctx context.Context, userID primitive.ObjectID, update bson.M) error {
	result, err := r.collection.UpdateByID(ctx, userID, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func (r *userRepository) StoreResetToken(ctx context.Context, token *models.PasswordResetToken) error {
	collection := r.db.Collection("password_resets")

	// Delete any existing tokens for this user
	_, err := collection.DeleteMany(ctx, bson.M{"userId": token.UserID})
	if err != nil {
		return err
	}

	_, err = collection.InsertOne(ctx, token)
	if err != nil {
		var mongoErr mongo.WriteException
		if errors.As(err, &mongoErr) {
			for _, writeErr := range mongoErr.WriteErrors {
				if writeErr.Code == 11000 { // Duplicate key error
					return errors.New("token already exists")
				}
			}
		}
		return err
	}
	return nil
}

func (r *userRepository) FindResetToken(ctx context.Context, token string) (*models.PasswordResetToken, error) {
	collection := r.db.Collection("password_resets")

	var resetToken models.PasswordResetToken
	err := collection.FindOne(ctx, bson.M{
		"token":     token,
		"used":      false,
		"expiresAt": bson.M{"$gt": time.Now()},
	}).Decode(&resetToken)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, mongo.ErrNoDocuments
		}
		return nil, err
	}

	return &resetToken, nil
}

func (r *userRepository) MarkResetTokenUsed(ctx context.Context, token string) error {
	collection := r.db.Collection("password_resets")

	result, err := collection.UpdateOne(
		ctx,
		bson.M{"token": token},
		bson.M{"$set": bson.M{"used": true}},
	)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}
