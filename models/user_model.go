package model

import (
	"context"
	"log"

	"github.com/carrington-115/api-intro/config"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type User struct {
	ID       bson.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	Name     string        `json:"name"`
	Email    string        `json:"email"`
	Password string        `json:"-"`
	Phone    string        `json:"phone_number"`
	Country  string        `json:"country"`
	City     string        `json:"city"`
	Login    bool          `json:"login"`
}

const db_name = "todos"
const collection_name = "users"

func InsertUser(user User) any {
	client := config.GetClient()
	userCollection := client.Database(db_name).Collection(collection_name)
	createdUser, err := userCollection.InsertOne(context.Background(), user)
	if err != nil {
		log.Fatal("An error occurred while created User -> Error: ", err)
	}
	return createdUser.InsertedID
}

func UpdateUserCredentials(user_id string) bool {
	client := config.GetClient()
	userCollection := client.Database(db_name).Collection(collection_name)
	id, err := bson.ObjectIDFromHex(user_id)

	// In case the Id that is provided is not a valid type
	if err != nil {
		log.Fatal("User provided wrong id, ", err)
	}

	filter := bson.M{"_id": id}

	// verify that user exist
	found := userCollection.FindOne(context.Background(), filter)
	if found == nil {
		log.Fatal("This user does not exist")
	}

	// update user name, email, phone, for now change login status
	update := bson.M{"$set": bson.M{"login": true}}
	updated, err := userCollection.UpdateOne(context.Background(), filter, update)

	if err != nil {
		log.Fatal("Error occured while updating this record -> Error: ", err)
	}

	return updated.Acknowledged
}
