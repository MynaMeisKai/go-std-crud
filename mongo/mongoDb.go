package mongo

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var StudentsData *mongo.Collection

func ConnectDatabase() {
	clientOpt := options.Client().ApplyURI("mongodb://localhost:27017/")
	client,err := mongo.Connect(context.TODO(),clientOpt)

	if err != nil {
		log.Fatal("error in connecting Database ",err)
	}
	log.Println("database Connected ...")

	StudentsData = client.Database("studentDetail").Collection("studentdatas")

}