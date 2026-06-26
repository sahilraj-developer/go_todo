package database

import (
	"context"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Collection is the MongoDB collection for todos
var Collection *mongo.Collection

// DB connection string
// For localhost MongoDB: "mongodb://localhost:27017"
const connectionString = "mongodb://localhost:27017"

// Database name
const dbName = "test"

// Collection name
const collName = "todolist"

func init() {
	// Set client options
	clientOptions := options.Client().ApplyURI(connectionString)

	// Connect to MongoDB
	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}

	// Check the connection
	err = client.Ping(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to MongoDB!")

	Collection = client.Database(dbName).Collection(collName)
	fmt.Println("Collection instance created!")
}
