package main

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"todo-sap-onboarding/internal/config"
	"todo-sap-onboarding/internal/config/db"
	"todo-sap-onboarding/internal/handlers"
	"todo-sap-onboarding/internal/middleware"
	"todo-sap-onboarding/internal/repository/database"
	"todo-sap-onboarding/internal/services"

	"github.com/rs/cors"
)

func main() {
	envConfig := config.LoadEnvVars("TODO_SERVER_HTTP_PORT")
	//envConfig := &config.Config{
	//	Port:       3030,
	//	DBHost:     "localhost",
	//	DBUser:     "genasim",
	//	DBPassword: "12345678",
	//	DBName:     "todo-onboarding",
	//}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := db.Connect(ctx, envConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	mux := http.NewServeMux()

	userRepo := database.NewUserRepo(pool)
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	taskRepo := database.NewTaskRepository(pool)
	taskService := services.NewTaskService(taskRepo)
	taskHandler := handlers.NewTaskHandler(taskService)

	tasklistMembersRepo := database.NewTasklistMembersRepository(pool)
	tasklistMembersService := services.NewTasklistMembersService(tasklistMembersRepo)

	listRepo := database.NewTaskListRepo(pool)
	listService := services.NewTaskListService(listRepo)
	listHandler := handlers.NewTaskListHandler(listService, taskService, tasklistMembersService, userService)

	mux.HandleFunc("GET /api/tasklists/", listHandler.GetAllLists)
	mux.HandleFunc("POST /api/tasklists/", listHandler.CreateList)
	mux.HandleFunc("GET /api/tasklists/{id}/", listHandler.GetTasklist)
	mux.HandleFunc("DELETE /api/tasklists/{id}/", listHandler.DeleteTaskList)

	mux.HandleFunc("GET /api/tasklists/{listId}/members/", listHandler.GetListMembers)
	mux.HandleFunc("POST /api/tasklists/{listId}/members/", listHandler.AddMemberToList)
	mux.HandleFunc("DELETE /api/tasklists/{listId}/members/{userId}/", listHandler.RemoveMemberFromList)

	mux.HandleFunc("GET /api/users/", userHandler.GetAllUsers)
	mux.HandleFunc("GET /api/users/{id}/", userHandler.GetUser)
	mux.HandleFunc("GET /api/users/{id}/tasks/", taskHandler.GetTasksForUser)
	mux.HandleFunc("POST /api/users/", userHandler.CreateUser)
	mux.HandleFunc("DELETE /api/users/{id}/", userHandler.DeleteUser)
	mux.HandleFunc("PUT /api/users/{id}/", userHandler.UpdateUser)

	mux.HandleFunc("POST /api/tasklists/{listId}/tasks/", taskHandler.CreateTask)
	mux.HandleFunc("GET /api/tasks/", taskHandler.GetTasks)
	mux.HandleFunc("GET /api/tasklists/{listId}/tasks/", taskHandler.GetTasksForList)
	mux.HandleFunc("GET /api/tasks/{id}/", taskHandler.GetTask)
	mux.HandleFunc("PUT /api/tasks/{id}/", taskHandler.UpdateTask)
	mux.HandleFunc("DELETE /api/tasks/{id}/", taskHandler.DeleteTask)

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:8080"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	mux.HandleFunc("/health", handlers.Health)
	httpRouter := middleware.With(mux, c.Handler, middleware.Logger, middleware.GithubAuth)

	errChan := make(chan error)
	ready := make(chan struct{})

	go func() {
		log.Print("Server is starting ... ")
		close(ready)
		errChan <- http.ListenAndServe(
			"0.0.0.0:"+strconv.Itoa(envConfig.Port), httpRouter,
		)
	}()

	<-ready
	log.Println("done!")
	log.Printf(`
|====================================================|
|   To-do REST server is listening on port %-5d     |
|====================================================|`, envConfig.Port)
	if err := <-errChan; err != nil {
		log.Fatal(err)
	}
}
