package mongoDB

import (
	"context"
	"time"

	"darky.foxowdv.net/internal/data"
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

func (m *MongoClient) GetBlogByID(blogid string, blog *data.Blog) error {
	collection := m.MDB.Database("darky_blogs").Collection("posts")

	filter := bson.M{"_id": blogid}

	err := collection.FindOne(context.TODO(), filter).Decode(blog)
	if err != nil {
		return err
	}
	return nil
}

func (m *MongoClient) GetBlogsByIDArray(blogid []string) ([]data.FeedBody, error) {
	collection := m.MDB.Database("darky_blogs").Collection("posts")
	var posts []data.FeedBody
	filter := bson.M{"_id": bson.M{"$in": blogid}}
	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	for cursor.Next(context.TODO()) {
		var post data.FeedBody
		if err := cursor.Decode(&post); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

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
