package db

import "go.mongodb.org/mongo-driver/mongo"

func AccessCodeCollectionInit() *mongo.Collection {
	return GetCollection("magic899_db", "access_codes")
}
