package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"todo-sap-onboarding/internal/config"
	"todo-sap-onboarding/internal/config/db"
	"todo-sap-onboarding/internal/handlers"
	"todo-sap-onboarding/internal/middleware"
	"todo-sap-onboarding/internal/repository/database"
	"todo-sap-onboarding/internal/services"
)

func main() {
	envConfig := config.LoadEnvVars()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.Connect(ctx, envConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	//taskSvc := services.NewTaskService(taskRepo, taskListRepo, userRepo)

	//taskHandler := handlers.NewTaskHandler(taskSvc)
	mux := http.NewServeMux()

	listRepo := database.NewTaskListRepo(pool)
	listService := services.NewTaskListService(listRepo)
	listHandler := handlers.NewTaskListHandler(listService)

	mux.HandleFunc("GET /api/tasklists/", listHandler.GetAllLists)
	mux.HandleFunc("POST /api/tasklists/", listHandler.CreateList)
	mux.HandleFunc("GET /api/tasklists/{id}/", listHandler.GetList)
	mux.HandleFunc("POST /api/tasklists/{id}/members/", listHandler.AddMember)
	mux.HandleFunc("DELETE /api/tasklists/{id}/", listHandler.DeleteTaskList)

	userRepo := database.NewUserRepo(pool)
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	mux.HandleFunc("GET /api/users/", userHandler.GetAllUsers)
	mux.HandleFunc("GET /api/users/{id}/", userHandler.GetUser)
	mux.HandleFunc("POST /api/users/", userHandler.CreateUser)
	mux.HandleFunc("DELETE /api/users/{id}/", userHandler.DeleteUser)
	mux.HandleFunc("PUT /api/users/{id}/", userHandler.UpdateUser)

	//mux.HandleFunc("POST /api/tasklists/{id}/tasks", taskHandler.CreateTask)

	httpRouter := middleware.With(mux, middleware.Logger, middleware.GithubAuth)

	errChan := make(chan error)
	ready := make(chan struct{})

	go func() {
		fmt.Print("Server is starting ... ")
		close(ready)
		errChan <- http.ListenAndServe(
			"0.0.0.0:"+strconv.Itoa(envConfig.Port), httpRouter,
		)
	}()

	<-ready
	fmt.Println("done!")
	fmt.Printf(`|===========================================|
|   Http server is listening on port %d
|===========================================|
`, envConfig.Port)
	if err := <-errChan; err != nil {
		log.Fatal(err)
	}
}
