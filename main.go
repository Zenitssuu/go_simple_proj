package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Todo struct {
	ID        bson.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	Completed bool          `json:"completed" bson:"completed"`
	Body      string        `json:"body" bson:"body"`
}

var collection *mongo.Collection

func main() {
	fmt.Println("starting go with freecodecamp")

	// var firstName string = "Siddhant"
	// lastName := "Saiba"

	// fmt.Println(firstName,lastName)

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	MONGO_URI := os.Getenv("MONGO_URI")

	clientOptions := options.Client().ApplyURI(MONGO_URI)
	client, err := mongo.Connect(clientOptions)

	if err != nil {
		log.Fatal(err)
	}

	defer client.Disconnect(context.Background())

	err = client.Ping(context.Background(), nil)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to MONGODB ATLAS")

	collection = client.Database("golang").Collection("todos")

	app := fiber.New()

	app.Get("/api/todos", getTodos)
	app.Post("/api/todos",createTodos);
	app.Patch("/api/todo/:id",patchTodo);
	app.Delete("/api/todo/:id",deleteTodo);

	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}

	log.Fatal(app.Listen("0.0.0.0:" + port))
}

func getTodos(c fiber.Ctx) error {
	var todos []Todo

	cursor, err := collection.Find(context.Background(), bson.M{})

	if err != nil {
		return err
	}

	defer cursor.Close(context.Background())

	for cursor.Next(context.Background()) {
		var todo Todo
		if err := cursor.Decode(&todo); err != nil {
			return err
		}
		todos = append(todos, todo)
	}

	return c.JSON(todos)
}

func createTodos(c fiber.Ctx) error {
	todo := new(Todo)

	if err := c.Bind().Body(todo); err != nil{
		return err;
	}

	if todo.Body == "" {
		return c.Status(400).JSON(fiber.Map{"error":"body can't be empty"})
	}

	insertResult, err := collection.InsertOne(context.Background(),todo);

	if err != nil {
		return err
	}

	todo.ID = insertResult.InsertedID.(bson.ObjectID)

	return c.Status(201).JSON(todo)
}

func patchTodo(c fiber.Ctx) error {
	id := c.Params("id")
	objectId,err := bson.ObjectIDFromHex(id);

	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error":"Invalid todo ID"})
	}

	filter := bson.M{"_id":objectId}
	update := bson.M{"$set":bson.M{"completed":true}}

	_, err = collection.UpdateOne(context.Background(),filter,update);

	if err!=nil{
		return err
	}

	return c.Status(200).JSON(fiber.Map{"msg":"success"});

}
func deleteTodo(c fiber.Ctx) error {
	id := c.Params("id")
	objectId,err := bson.ObjectIDFromHex(id);

	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error":"Invalid todo ID"})
	}
	
	filter := bson.M{"_id":objectId}

	_,err = collection.DeleteOne(context.Background(),filter)

	if err!=nil{
		return err
	}

	return c.Status(200).JSON(fiber.Map{"msg":"success"});
}
