package repository

import "go.mongodb.org/mongo-driver/mongo"

type Repository struct {
	UsersRepository
	DiaryRepository
}

func NewRepository(client *mongo.Client, database string) *Repository {
	registerUser := NewRegisterUser(client, database, "register")
	diary := NewDiary(client, database, "diary")
	return &Repository{
		UsersRepository: registerUser,
		DiaryRepository: diary,
	}
}
