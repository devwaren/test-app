package update

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func SyncDatabase(sourceURI, destinationURI string) error {
	log.Printf("Starting data synchronization from %s to %s...", sourceURI, destinationURI)

	// Connect to the source database
	sourceClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(sourceURI))
	if err != nil {
		return err
	}
	defer sourceClient.Disconnect(context.Background())

	// Connect to the destination database
	destinationClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(destinationURI))
	if err != nil {
		return err
	}
	defer destinationClient.Disconnect(context.Background())

	// List all databases in the source
	databases, err := sourceClient.ListDatabaseNames(context.Background(), bson.M{})
	if err != nil {
		return err
	}

	for _, dbName := range databases {
		if dbName == "admin" || dbName == "local" || dbName == "config" || dbName == "sample_mflix" {
			continue // Skip system databases
		}

		// List all collections in the current database
		collections, err := sourceClient.Database(dbName).ListCollectionNames(context.Background(), bson.M{})
		if err != nil {
			log.Printf("Failed to list collections for database %s: %v\n", dbName, err)
			continue
		}

		for _, collectionName := range collections {
			log.Printf("Synchronizing collection %s from database %s...", collectionName, dbName)

			// Read all documents from the source collection
			cursor, err := sourceClient.Database(dbName).Collection(collectionName).Find(context.Background(), bson.M{})
			if err != nil {
				log.Printf("Failed to read data from collection %s in database %s: %v\n", collectionName, dbName, err)
				continue
			}

			var documents []interface{}
			if err = cursor.All(context.Background(), &documents); err != nil {
				log.Printf("Failed to decode documents from collection %s in database %s: %v\n", collectionName, dbName, err)
				continue
			}

			// Clear the destination collection before inserting new data
			_, err = destinationClient.Database(dbName).Collection(collectionName).DeleteMany(context.Background(), bson.M{})
			if err != nil {
				log.Printf("Failed to clear data in collection %s of database %s: %v\n", collectionName, dbName, err)
				continue
			}

			// Insert all documents into the destination collection
			if len(documents) > 0 {
				_, err = destinationClient.Database(dbName).Collection(collectionName).InsertMany(context.Background(), documents)
				if err != nil {
					log.Printf("Failed to write data to collection %s in database %s: %v\n", collectionName, dbName, err)
				} else {
					log.Printf("Synchronized collection %s from database %s successfully!", collectionName, dbName)
				}
			}
		}
	}

	return nil
}
