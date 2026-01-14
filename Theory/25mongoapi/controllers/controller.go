package controller

import (
	"context"
	"fmt"
	"log"
	"mongoapi/model"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const connectString = "mongodb+srv://learngo:temp@123@cluster0.mn3cnxe.mongodb.net/?appName=Cluster0"

const dbName = "netflix"
const colName = "watchlist"

//MOST IMPORTANT
var collection *mongo.Collection

//connect with mongoDB

//In Go, init() is a special function.It runs automatically before main().
func init()  {
	//client option
	clientOption := options.Client().ApplyURI(connectString)

	//connect to mongoDB
	client ,err := mongo.Connect(clientOption)
	if err!=nil{
		log.Fatal(err)
	}
	fmt.Println("mongoDB connection connected successfully")

	//conllection instance
	collection = client.Database(dbName).Collection(colName)

	fmt.Println("collection instance is ready")
}

func handleError(err error)  {
	if err!=nil{
		log.Fatal(err)
	}
}


//MONGODB helpers

//insert one movie
func insertOneMovie(movie model.Netflix)  {
	inserted,err:=collection.InsertOne(context.Background(),movie)
	handleError(err)
	fmt.Println("inserted one movie with ID:",inserted.InsertedID)
}

//update one movie
func updateOneMovie(movieId string){
	id,_ := primitive.ObjectIDFromHex(movieId)
	filter := bson.M{"_id":id}
	update := bson.M{"$set": bson.M{"watched":true}}

	result , err := collection.UpdateOne(context.Background(),filter,update)
	handleError(err)
	fmt.Println("modified count:",result.ModifiedCount)
}

//delete one record
func deleteOneMovie(movieId string){
	id,_ := primitive.ObjectIDFromHex(movieId)
	filter := bson.M{"_id":id}
	deleteCount , err := collection.DeleteOne(context.Background(),filter)
	if err!=nil{
		log.Fatal(err)
	}
	fmt.Println("Deleted count:", deleteCount.DeletedCount)
}

//delete all records

func deleteMany(){
	deleteCount,err := collection.DeleteMany(context.Background(),bson.D{{}},nil)
	if err != nil{
		log.Fatal(err)
	}
	fmt.Println(deleteCount.DeletedCount)
}

func GetAllMovies()[]primitive.M{
	cur, err := collection.Find(context.Background(),bson.D{{}})
	if err!=nil{
		log.Fatal(err)
	}

	var movies []primitive.M

	for cur.Next(context.Background()){
		var movie bson.M
		err := cur.Decode(&movie)
		if err!=nil{
			log.Fatal(err)
		}
		// movies = append(movies, movie)
	}
	defer cur.Close(context.Background())
	return movies	
}
