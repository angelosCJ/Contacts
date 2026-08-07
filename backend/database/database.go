package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var DB *mongo.Database

func DatabaseConnection() {

	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		log.Fatal("Missing MONGO_URI environment variable")
	}

	client, err := mongo.Connect(
		options.Client().ApplyURI(uri),
	)

	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = client.Ping(ctx, nil)

	if err != nil {
		log.Fatal("MongoDB connection failed:", err)
	}

	DB = client.Database("contacts")

	fmt.Println("✅ Connected to MongoDB!")
}

func GetCollection(name string) *mongo.Collection {
	return DB.Collection(name)
}
