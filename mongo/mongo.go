package mongo

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	Client          *mongo.Client
	UsersCollection *mongo.Collection
	TasksCollection *mongo.Collection
)

// Initialize MongoDB connection, collections, and indexes
func init() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file:", err)
	}

	mongoURI := os.Getenv("MONGO_URI")
	dbName := os.Getenv("DB_NAME")
	colName1 := os.Getenv("COL_NAME1")
	colName2 := os.Getenv("COL_NAME2")

	if mongoURI == "" || dbName == "" || colName1 == "" || colName2 == "" {
		log.Fatal("Missing required environment variables in .env file")
	}

	// Create MongoDB client
	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		log.Fatal("MongoDB connection failed:", err)
	}

	// Assign global client
	Client = client

	// Verify connection with a 5-second ping
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := Client.Ping(ctx, nil); err != nil {
		log.Fatal("MongoDB ping failed:", err)
	}

	fmt.Println("MongoDB connection successful")

	// Assign collections
	UsersCollection = Client.Database(dbName).Collection(colName1)
	TasksCollection = Client.Database(dbName).Collection(colName2)
	fmt.Println("Database and collections initialized")

	// Create indexes
	if err := createIndexes(); err != nil {
		log.Fatal("Failed to create indexes:", err)
	}
	fmt.Println("Indexes created successfully")
}

// createIndexes sets up unique indexes for users and tasks
func createIndexes() error {
	// Unique index on username
	userIndex := mongo.IndexModel{
		Keys:    bson.M{"username": 1},
		Options: options.Index().SetUnique(true),
	}
	if _, err := UsersCollection.Indexes().CreateOne(context.Background(), userIndex); err != nil {
		return fmt.Errorf("user index error: %w", err)
	}

	// Unique index on (username, taskname)
	taskIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "username", Value: 1}, {Key: "taskname", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	if _, err := TasksCollection.Indexes().CreateOne(context.Background(), taskIndex); err != nil {
		return fmt.Errorf("task index error: %w", err)
	}

	return nil
}

// Disconnect safely disconnects MongoDB client
func Disconnect() {
	if Client == nil {
		return
	}
	if err := Client.Disconnect(context.Background()); err != nil {
		log.Println("Error disconnecting MongoDB:", err)
	} else {
		fmt.Println("MongoDB disconnected")
	}
}
