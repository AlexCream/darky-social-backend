package mongoDB

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MongoClient struct {
	MDB *mongo.Client
}

func (m *MongoClient) InsertNewBlog(datos interface{}) (*mongo.InsertOneResult, error) {

	collection := m.MDB.Database("darky_blogs").Collection("posts")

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

func (m *MongoClient) RealDeleteBlog(blogid string) (*mongo.DeleteResult, error) {
	collection := m.MDB.Database("darky_blogs").Collection("posts")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Convertir el string del ObjectID a primitive.ObjectID
	objID, err := primitive.ObjectIDFromHex(blogid)
	if err != nil {
		return nil, err
	}

	// Crear filtro por _id
	filter := bson.M{"_id": objID}

	return collection.DeleteOne(ctx, filter)
}
