package mongoDB

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MongoClient struct {
	MDB *mongo.Client
}

func (m *MongoClient) InsertarEjemplo(datos interface{}) (*mongo.InsertOneResult, error) {

	collection := m.MDB.Database("darky_blogs").Collection("pruebas")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return collection.InsertOne(ctx, datos)
	/*
	   collection.FindOne()
	   collection.Find()

	   collection.InsertMany()
	   collection.InsertOne()

	   collection.DeleteMany()
	   collection.DeleteOne()

	   collection.UpdateByID()
	   collection.UpdateMany()
	   collection.UpdateOne()
	*/
}
