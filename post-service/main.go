package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/robfig/cron/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Post maps to BSON for Mongo
type Post struct {
	ID      primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	UserID  string `bson:"user_id" json:"user_id"`
	Content string `bson:"content" json:"content"`
}

var client *mongo.Client
var collection *mongo.Collection
var lastCheckTime time.Time

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongoURI := os.Getenv("MONGO_URI")
	var err error
	client, err = mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal(err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Could not connect to MongoDB:", err)
	}

	collection = client.Database("social_app").Collection("posts")
	log.Println("Connected to MongoDB!")

	lastCheckTime = time.Now()
	c := cron.New()
	c.AddFunc("@every 1m", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		lastCheckObjectID := primitive.NewObjectIDFromTimestamp(lastCheckTime)

		filter := bson.M{"_id": bson.M{"$gt": lastCheckObjectID}}
		opts := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}) // sort by ID ascending
		cursor, err := collection.Find(ctx, filter, opts)
		if err != nil {
			log.Printf("Cron job: failed to find new posts: %v", err)
			return
		}
		defer cursor.Close(ctx)

		var newPosts []Post
		if err = cursor.All(ctx, &newPosts); err != nil {
			log.Printf("Cron job: failed to decode new posts: %v", err)
			return
		}

		if len(newPosts) > 0 {
			log.Printf("Found %d new posts", len(newPosts))
			for _, post := range newPosts {
				log.Printf("New post: ID=%s, UserID=%s, Content=%s", post.ID.Hex(), post.UserID, post.Content)
			}
			lastPost := newPosts[len(newPosts)-1]
			lastCheckTime = lastPost.ID.Timestamp()
		}
	})
	c.Start()
	log.Println("Cron job scheduled to check for new posts every minute.")

	http.HandleFunc("POST /posts", createPost)
	http.HandleFunc("GET /posts/{user_id}", getPostsByUser)
	http.HandleFunc("GET /feed/{user_id}", getFeed)

	log.Println("Post Service running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func createPost(w http.ResponseWriter, r *http.Request) {
	var post Post
	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.InsertOne(ctx, post)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func getPostsByUser(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("user_id")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var posts []Post
	if err = cursor.All(ctx, &posts); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(posts)
}


func getFeed(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("user_id")
	relationshipServiceURL := os.Getenv("RELATIONSHIP_SERVICE_URL")

	resp, err := http.Get(fmt.Sprintf("%s/following/%s", relationshipServiceURL, userID))
	if err != nil {
		http.Error(w, "Failed to call relationship service", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	var followingIDs []string
	if err := json.NewDecoder(resp.Body).Decode(&followingIDs); err != nil {
		http.Error(w, "Failed to decode following list", http.StatusInternalServerError)
		return
	}
	if len(followingIDs) == 0 {
		json.NewEncoder(w).Encode([]Post{})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"user_id": bson.M{"$in": followingIDs}}
	
	opts := options.Find().SetSort(bson.D{{Key: "_id", Value: -1}})
	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer cursor.Close(ctx)

	var posts []Post
	if err = cursor.All(ctx, &posts); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(posts)
}
