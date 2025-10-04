package models

import (
	"time"
)

type Diary struct {
	UserID string    `json:"user_id" bson:"user_id"`
	Date   time.Time `json:"date" bson:"date"`
	Urges  string    `json:"urges" bson:"urges,omitempty"`
	Mood   string    `json:"mood" bson:"mood,omitempty"`
	Notes  string    `json:"notes" bson:"notes,omitempty"`
	Todo   []TODO    `json:"todos" bson:"todos,omitempty"`
	Goals  []Goals   `json:"goals" bson:"goals,omitempty"`
}

type TODO struct {
	Task string `json:"task" bson:"task"`
	Done bool   `json:"done" bson:"done"`
}

type Goals struct {
	Goal string `json:"goal" bson:"goal"`
	Done bool   `json:"done" bson:"done"`
}
