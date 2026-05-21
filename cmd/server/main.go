package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"todo-sap-onboarding/internal/handlers"
	"todo-sap-onboarding/internal/middleware"
	"todo-sap-onboarding/internal/repository/memory"
	"todo-sap-onboarding/internal/services"
)

func main() {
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

	httpRouter := middleware.With(mux, middleware.Logger, middleware.GithubAuth)

	var PORT = 3333
	if _, ok := os.LookupEnv("TODO_SERVER_PORT"); !ok {
		fmt.Println("Could not find TODO_SERVER_PORT env set; defaulting to 3333")
	} else {
		PORT, _ = strconv.Atoi(os.Getenv("TODO_SERVER_PORT"))
	}

	errChan := make(chan error)
	ready := make(chan struct{})

	go func() {
		fmt.Print("Server is starting ... ")
		close(ready)
		errChan <- http.ListenAndServe("localhost:"+strconv.Itoa(PORT), httpRouter)
	}()

	<-ready
	fmt.Println("done!")
	fmt.Printf(`|===========================================|
|   Http server is listening on port %d
|===========================================|
`, PORT)
	if err := <-errChan; err != nil {
		log.Fatal(err)
	}
}
