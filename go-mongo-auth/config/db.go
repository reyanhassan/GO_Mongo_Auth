package config

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

// ConnectDB initializes the MongoDB connection
// This function connects to MongoDB and sets up the database instance
func ConnectDB() {
	// MongoDB connection string
	//
	// OPTION 1: Local MongoDB (if installed locally)
	// uri := "mongodb://localhost:27017"
	//
	// OPTION 2: MongoDB Atlas (cloud - recommended for beginners)
	// Replace USERNAME, PASSWORD, and CLUSTER with your Atlas credentials
	// Format: "mongodb+srv://USERNAME:PASSWORD@CLUSTER.mongodb.net/?retryWrites=true&w=majority"
	// Example: "mongodb+srv://myuser:mypass123@cluster0.abc123.mongodb.net/?retryWrites=true&w=majority"
	//
	// See MONGODB_SETUP.md for detailed setup instructions

	// TODO: Update this with your MongoDB connection string
	// NOTE: If your password contains special characters like @, %, or /,
	// you must URL-encode them. Example: "@" becomes "%40".
	// The encoded password below is "wm6@8VTq" -> "wm6%408VTq".
	uri := "mongodb+srv://hassanreyan3_db_user:wm6%408VTq@cluster1.qrmyjno.mongodb.net/?appName=Cluster1" // Change this to your connection string

	// Create context with timeout for connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Create MongoDB client options
	clientOptions := options.Client().ApplyURI(uri)

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	// Ping the database to verify connection
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Failed to ping MongoDB:", err)
	}

	log.Println("Successfully connected to MongoDB!")

	// Set the database instance
	// "go_auth" is the database name - you can change it
	DB = client.Database("go_auth")
}

// GetDB returns the database instance
func GetDB() *mongo.Database {
	return DB
}
