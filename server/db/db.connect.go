package db

import (
	"context"
	"log"
	"magic899-server/server/update"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client

// Initialize the MongoDB connection and optionally handle synchronization
func Init() {
	onlineURI := os.Getenv("MONGO_URI_ONLINE")
	offlineURI := os.Getenv("MONGO_URI_OFFLINE")

	if onlineURI == "" || offlineURI == "" {
		log.Fatal("MONGO_URI_ONLINE or MONGO_URI_OFFLINE environment variables not set")
	}

	// Determine if "sync" argument is passed
	var isSync bool
	if len(os.Args) > 1 && os.Args[1] == "sync" {
		isSync = true
	}

	// Try connecting to the online database first
	client, err := connectToDatabase(onlineURI, "online")
	if err != nil {
		log.Println("Failed to connect to the online database, attempting offline connection...")

		// Fallback to offline/local database
		client, err = connectToDatabase(offlineURI, "offline")
		if err != nil {
			log.Fatal("Failed to connect to the offline database:", err)
		}
	}

	if isSync {
		log.Println("Synchronization process started...")
		if err := update.SyncDatabase(onlineURI, offlineURI); err != nil {
			log.Fatalf("Synchronization failed: %v", err)
		}
		log.Println("Synchronization completed successfully!")
		os.Exit(0) // Exit after completing synchronization
	}

	log.Println("MongoDB connection established successfully!")
	Client = client
}

// connectToDatabase establishes a MongoDB connection with a given URI
func connectToDatabase(uri string, connectionType string) (*mongo.Client, error) {
	log.Printf("Attempting to connect to the %s database...", connectionType)

	clientOptions := options.Client().ApplyURI(uri)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Verify connection
	if err = client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	log.Printf("Successfully connected to the %s database!", connectionType)
	return client, nil
}

// GetCollection retrieves a collection from the database
func GetCollection(dbName, collectionName string) *mongo.Collection {
	if Client == nil {
		log.Fatal("MongoDB client is not initialized. Call db.Init() first.")
	}
	return Client.Database(dbName).Collection(collectionName)
}
