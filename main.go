package main

import (
	"blogAPI/database"
	"blogAPI/handlers"
	"blogAPI/middleware"
	"fmt"

	"net/http"
)

func main() {
	database.InitDB()
	//open the database
	r := mux.NewRouter()

	//public routes
	r.HandleFunc("/register", handlers.RegisterUser)
	r.HandleFunc("/login", handlers.Login)
	r.HandleFunc("/posts", handlers.GetAllPosts)

	//protected routes
protectRoutes := r.PathPrefix("/").SubRouter()
protectRoutes.Use(middleware.AuthMiddleware)

protectRoutes.HandleFunc("/create", handlers.CreatePost)
	var err error
	//start server
	fmt.Println("server is running!")
	http.ListenAndServe(":8081", nil)
	if err != nil {
		panic(err)
	}
}
