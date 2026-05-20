package main

import (
	"fmt"
	"log"
	"net/http"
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

	//userSvc := services.NewUserService(userRepo, "my-github-org")
	listSvc := services.NewTaskListService(taskListRepo, userRepo)
	taskSvc := services.NewTaskService(taskRepo, taskListRepo, userRepo)

	//userHandler := handlers.NewUserHandler(userSvc)
	listHandler := handlers.NewTaskListHandler(listSvc)
	taskHandler := handlers.NewTaskHandler(taskSvc)

	mux := http.NewServeMux()

	//mux.HandleFunc("POST /api/users/sync", userHandler.SyncGitHubUser)
	mux.HandleFunc("POST /api/lists", listHandler.CreateList)
	mux.HandleFunc("GET /api/lists/{id}", listHandler.GetList)
	mux.HandleFunc("POST /api/lists/{id}/members", listHandler.AddMember)
	mux.HandleFunc("POST /api/lists/{id}/tasks", taskHandler.CreateTask)

	const PORT = 8000
	errChan := make(chan error)
	ready := make(chan struct{})

	go func() {
		fmt.Print("Server is starting ... ")
		close(ready)
		errChan <- http.ListenAndServe("localhost:"+strconv.Itoa(PORT), middleware.With(mux, middleware.Logger))
	}()

	<-ready
	fmt.Println("done!")
	fmt.Printf(`|===========================================|
|	Http server is listening on port %d   |
|===========================================|
`, PORT)
	if err := <-errChan; err != nil {
		log.Fatal(err)
	}
}
