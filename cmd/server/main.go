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
	"todo-sap-onboarding/internal/repository/memory"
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

	httpRouter := initRouter()

	errChan := make(chan error)
	ready := make(chan struct{})

	go func() {
		fmt.Print("Server is starting ... ")
		close(ready)
		errChan <- http.ListenAndServe(
			"localhost:"+strconv.Itoa(envConfig.Port), *httpRouter,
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

func initRouter() *http.Handler {
	userRepo := memory.NewUserRepo()
	taskListRepo := memory.NewTaskListRepo()
	taskRepo := memory.NewTaskRepo()

	listSvc := services.NewTaskListService(taskListRepo, userRepo)
	taskSvc := services.NewTaskService(taskRepo, taskListRepo, userRepo)

	listHandler := handlers.NewTaskListHandler(listSvc)
	taskHandler := handlers.NewTaskHandler(taskSvc)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/lists", listHandler.CreateList)
	mux.HandleFunc("GET /api/lists/{id}", listHandler.GetList)
	mux.HandleFunc("POST /api/lists/{id}/members", listHandler.AddMember)
	mux.HandleFunc("POST /api/lists/{id}/tasks", taskHandler.CreateTask)

	return new(middleware.With(mux, middleware.Logger, middleware.GithubAuth))
}
