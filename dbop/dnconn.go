package dbop

import (
	"context"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log"
	"time"
)

var (
	Mongodburl         = "mongodb://username:password@127.0.0.1:27017"
	Dbname             = "database"
	Dbcollectiontxdata = "tableone"
	Dbcollectionfee    = "tabletwo"
	Mongoclient        *mongo.Client
)

func init() {
	Mongoclient = GetMongoClient(Mongodburl)
}

func GetMongoClient(url string) *mongo.Client {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(
		url,
	))

	if err != nil {
		log.Fatalf("err in conn MonggoDB: %v", err)

	}

	return client
}

func GetCollection(dbcollection string) *mongo.Collection {
	//err = client.Ping(context.TODO(), nil)
	//if err != nil {
	//	log.Fatalf("error in connecting mongodb: %v", err)
	//}

	database := Mongoclient.Database(Dbname)
	collection := database.Collection(dbcollection)
	return collection
}
