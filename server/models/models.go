package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// ToDoList represents a todo list item.
type ToDoList struct {
	ID     primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Title  string             `bson:"title,omitempty" json:"title,omitempty"`
	Status bool               `bson:"status,omitempty" json:"status,omitempty"`
}
