package repository

import (
	"context"
	"errors"

	"github.com/Nareshvaithi/diary/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UsersRepository interface {
	AddUser(ctx context.Context, userReq *models.RegisterRequest) error
	GetUsers(ctx context.Context, users []models.Users) (*[]models.Users, error)
	UserAlreadyExists(ctx context.Context, email string) (bool, error)
	Login(ctx context.Context, userReq *models.LoginRequest) (*models.Users, error)
}

type Register struct {
	Client     *mongo.Client
	Database   string
	Collection string
}

func NewRegisterUser(client *mongo.Client, database string, collection string) *Register {
	return &Register{
		Client:     client,
		Database:   database,
		Collection: collection,
	}
}

func (r *Register) AddUser(ctx context.Context, userReq *models.RegisterRequest) error {
	collection := r.Client.Database(r.Database).Collection(r.Collection)

	_, err := collection.InsertOne(ctx, userReq)
	if err != nil {
		return err
	}

	return nil
}

func (r *Register) GetUsers(ctx context.Context, users []models.Users) (*[]models.Users, error) {
	collection := r.Client.Database(r.Database).Collection(r.Collection)

	cursor, err := collection.Find(ctx, users)
	if err != nil {
		return nil, err
	}

	var usersList []models.Users
	if err = cursor.All(ctx, &usersList); err != nil {
		return nil, err
	}

	return &usersList, nil
}

func (r *Register) UserAlreadyExists(ctx context.Context, email string) (bool, error) {
	collection := r.Client.Database(r.Database).Collection(r.Collection)

	var user *models.Users
	err := collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return false, nil
		} else {
			return false, err
		}
	}
	return true, err
}

func (r *Register) Login(ctx context.Context, userReq *models.LoginRequest) (*models.Users, error) {
	collection := r.Client.Database(r.Database).Collection(r.Collection)

	var user models.Users

	// Query: match either username or email + password
	filter := bson.M{
		"$or": []bson.M{
			{"username": userReq.UsernameOrEmail},
			{"email": userReq.UsernameOrEmail},
		},
		"password": userReq.Password,
	}

	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil // user not found
		}
		return nil, err
	}

	return &user, nil
}
