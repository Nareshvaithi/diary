package repository

import (
	"context"

	"github.com/Nareshvaithi/diary/internal/models"

	"go.mongodb.org/mongo-driver/mongo"
)

type Diary struct {
	Client     *mongo.Client
	Database   string
	Collection string
}

func NewDiary(client *mongo.Client, database string, collection string) *Diary {
	return &Diary{
		Client:     client,
		Database:   database,
		Collection: collection,
	}
}

type DiaryRepository interface {
	// FindAll() ([]Diary, error)
	// FindOne(id string) (Diary, error)
	WriteDiary(ctx context.Context, diary *models.Diary) error
	// Update(diary Diary) (Diary, error)
	// Delete(id string) error
}

func (d *Diary) WriteDiary(ctx context.Context, diary *models.Diary) error {
	collection := d.Client.Database(d.Database).Collection(d.Collection)

	_, err := collection.InsertOne(ctx, diary)
	if err != nil {
		return err
	}
	return nil
}
