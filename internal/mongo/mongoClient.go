package mongoDB

import (
	"context"
	"time"

	"darky.foxowdv.net/internal/data"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MongoClient struct {
	MDB *mongo.Client
}

func (m *MongoClient) InsertNewBlog(datos data.Blog) (*mongo.InsertOneResult, error) {

	collection := m.MDB.Database("darky_blogs").Collection("posts")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return collection.InsertOne(ctx, datos)

}

func (m *MongoClient) RealDeleteBlog(blogid string) (*mongo.DeleteResult, error) {
	collection := m.MDB.Database("darky_blogs").Collection("posts")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Crear filtro por _id
	filter := bson.M{"_id": blogid}

	return collection.DeleteOne(ctx, filter)
}

func (m *MongoClient) GetBlogByID(blogid string, blog *data.Blog) error {
	collection := m.MDB.Database("darky_blogs").Collection("posts")

	filter := bson.M{"_id": blogid}

	err := collection.FindOne(context.TODO(), filter).Decode(blog)
	if err != nil {
		return err
	}

	update := bson.M{
		"$inc": bson.M{
			"metadata.views": 1,
		},
	}

	_, err = collection.UpdateOne(context.TODO(), filter, update)
	if err != nil {
		return err
	}

	return nil
}

func (m *MongoClient) GetBlogsByIDArray(recentPosts []data.RecentPost) ([]data.FeedBody, error) {
	targetIDs := make([]string, 0, len(recentPosts))
	sqlDataMap := make(map[string]data.RecentPost)

	for _, p := range recentPosts {
		targetIDs = append(targetIDs, p.ID)
		sqlDataMap[p.ID] = p
	}

	collection := m.MDB.Database("darky_blogs").Collection("posts")

	opts := options.Find().
		SetSort(bson.D{
			{"metadata.dates.published_at", -1}, // -1 = DESC (más recientes primero)
		})

	filter := bson.M{"_id": bson.M{"$in": targetIDs}}

	cursor, err := collection.Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	posts := make([]data.FeedBody, 0, len(recentPosts))

	for cursor.Next(context.TODO()) {
		var post data.FeedBody
		if err := cursor.Decode(&post); err != nil {
			return nil, err
		}
		if sqlInfo, found := sqlDataMap[post.ID]; found {
			post.Stars = sqlInfo.Rating
			post.AuthorName = sqlInfo.AuthorName
			post.MyReaction = sqlInfo.MyReaction
			post.Favorite = sqlInfo.Favorite
		}

		posts = append(posts, post)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

func (m *MongoClient) UpdateBlog(datos data.Blog) (*mongo.UpdateResult, error) {
	collection := m.MDB.Database("darky_blogs").Collection("posts")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	update := bson.M{
		"$set": bson.M{
			"title":                     datos.Title,
			"description":               datos.Description,
			"content_body":              datos.ContentBody,
			"tags":                      datos.Tags,
			"metadata.dates.updated_at": time.Now(),
		},
	}

	filter := bson.M{"_id": datos.ID, "author_id": datos.AuthorID}

	result, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return nil, err
	}

	return result, err
}

func (m *MongoClient) GetBlogsByTitle(title string, page int, blogs *[]data.PostByTitle) error {
	const pageSize = 10
	offset := page * pageSize

	collection := m.MDB.Database("darky_blogs").Collection("posts")
	ctx := context.TODO()

	pipeline := mongo.Pipeline{
		{{"$match", bson.M{
			"status": true,
			"title": bson.M{
				"$regex":   title,
				"$options": "i",
			},
		}}},
		{{"$addFields", bson.M{
			"popularity": bson.M{
				"$multiply": bson.A{
					"$metadata.views",
					"$reactions",
				},
			},
		}}},
		{{"$sort", bson.M{
			"popularity": -1,
		}}},
		{{"$skip", offset}},
		{{"$limit", pageSize}},
		{{"$project", bson.M{
			"_id":       1,
			"author_id": 1,
			"title":     1,
			"reactions": 1,
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, blogs); err != nil {
		return err
	}

	return nil
}

func (m *MongoClient) SetBlogStatus(status bool, blog_id string) error {
	collection := m.MDB.Database("darky_blogs").Collection("posts")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	update := bson.M{
		"$set": bson.M{
			"status":                    status,
			"metadata.dates.updated_at": time.Now(),
		},
	}

	filter := bson.M{"_id": blog_id}

	_, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	return err
}

func (m *MongoClient) UpdateBlogScore(score float32, blog_id string) error {
	collection := m.MDB.Database("darky_blogs").Collection("posts")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	update := bson.M{
		"$set": bson.M{
			"reactions": score,
		},
	}

	filter := bson.M{"_id": blog_id}

	_, err := collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	return err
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
