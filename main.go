package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
)

type Todo struct {
	ID int `json:"id"`
	Completed bool `json:"completed"`
	Body string `json:"body"`
}


func main(){
	fmt.Println("starting go with freecodecamp")

	// var firstName string = "Siddhant"
	// lastName := "Saiba"

	// fmt.Println(firstName,lastName)

	err := godotenv.Load(".env");
	if err != nil {
		log.Fatal("Error loading .env file");
	}

	PORT := os.Getenv("PORT");

	app := fiber.New();

	todos := []Todo{}

	app.Get("/",func(c fiber.Ctx) error {
		return c.Status(200).JSON(todos)
	})

	app.Post("/api/todos",func(c fiber.Ctx) error {
		todo := &Todo{} // {id: 0, completed: false, body=""}
		if err := c.Bind().Body(todo); err != nil{
			return err
		}

		if todo.Body == "" {
			return c.Status(400).JSON(fiber.Map{"error":"Todod body is required"})
		}

		todo.ID = len(todos)+1;
		todos = append(todos, *todo);

		return c.Status(200).JSON(todo);
	})

	app.Patch("/api/todos/:id",func(c fiber.Ctx) error {
		id := c.Params("id")

		for i, todo := range todos{
			if fmt.Sprint(todo.ID) == id {
				todos[i].Completed = true
				return c.Status(200).JSON(todo)
			}
		}
		return c.Status(404).JSON(fiber.Map{"msg":"todo not found"});
	})

	app.Delete("/api/todos/:id",func(c fiber.Ctx) error {
		id := c.Params("id")

		for i, todo := range todos{
			if fmt.Sprint(todo.ID) == id {
				todos = append(todos[:i],todos[i+1:]...);
				return c.Status(200).JSON(todos)
			}
		}

		return c.Status(404).JSON(fiber.Map{"msg":"todo not found"})
	})

	log.Fatal(app.Listen(":"+PORT))
}