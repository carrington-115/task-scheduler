package config

import (
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// configure database connection
const connection_string = ""

var userCollection *mongo.Collection

func ConnectToDB(db_name, collection_name string) {
	// connect to the database using client settings

	client_options := options.Client().ApplyURI(connection_string)
	client, err := mongo.Connect(client_options)

	if err != nil {
		log.Fatal(err)
	}

	userCollection = client.Database(db_name).Collection(collection_name)
	fmt.Println("Database is connected")
}

func GetClient() *mongo.Client {
	client_options := options.Client().ApplyURI(connection_string)
	client, err := mongo.Connect(client_options)
	if err != nil {
		log.Fatal(err)
	}

	return client
}
