package main

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"todo-sap-onboarding/internal/config"
	"todo-sap-onboarding/internal/config/db"
	"todo-sap-onboarding/internal/graph"
	"todo-sap-onboarding/internal/graph/directives"
	"todo-sap-onboarding/internal/handlers"
	"todo-sap-onboarding/internal/middleware"
	"todo-sap-onboarding/internal/repository/database"
	"todo-sap-onboarding/internal/services"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	webCors "github.com/rs/cors"
	"github.com/vektah/gqlparser/v2/ast"
)

func main() {
	envConfig := config.LoadEnvVars("TODO_SERVER_GRAPHQL_PORT")
	//envConfig := &config.Config{
	//	Port:       3031,
	//	DBHost:     "localhost",
	//	DBUser:     "genasim",
	//	DBPassword: "12345678",
	//	DBName:     "todo-onboarding",
	//}

	ctx := context.Background()

	pool, err := db.Connect(ctx, envConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	userRepo := database.NewUserRepo(pool)
	userService := services.NewUserService(userRepo)

	taskRepo := database.NewTaskRepository(pool)
	taskService := services.NewTaskService(taskRepo)

	listRepo := database.NewTaskListRepo(pool)
	listService := services.NewTaskListService(listRepo)

	tasklistMembersRepo := database.NewTasklistMembersRepository(pool)
	tasklistMembersService := services.NewTasklistMembersService(tasklistMembersRepo)

	resolver := &graph.Resolver{}
	resolver.SetTaskService(taskService)
	resolver.SetTasklistService(listService)
	resolver.SetUserService(userService)
	resolver.SetTasklistMembersService(tasklistMembersService)

	graphConfig := graph.Config{
		Resolvers: resolver,
		Directives: graph.DirectiveRoot{
			Auth:     directives.AuthDirective(userService),
			IsOwner:  directives.IsOwnerDirective(listService),
			IsMember: directives.IsMemberDirective(tasklistMembersService),
		}}
	srv := handler.New(graph.NewExecutableSchema(graphConfig))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	cors := webCors.New(webCors.Options{
		AllowedOrigins:   []string{"http://localhost:8080"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	http.Handle("/", playground.Handler("GraphQL playground", "/graph"))
	http.Handle("/graph", middleware.With(srv, cors.Handler, middleware.HttpContext, middleware.Dataloaders(taskService, listService, userService, tasklistMembersService)))
	http.HandleFunc("/health", handlers.Health)

	errChan := make(chan error)
	ready := make(chan struct{})

	go func() {
		log.Print("Server is starting ... ")
		close(ready)
		errChan <- http.ListenAndServe("0.0.0.0:"+strconv.Itoa(envConfig.Port), nil)
	}()

	<-ready
	log.Println("done!")
	log.Printf(`
|====================================================|
|   To-do GraphQL server is listening on port %-5d  |
|====================================================|
GraphQL endpoint:    http://localhost:%d/graph
GraphQL playground:  http://localhost:%d
`, envConfig.Port, envConfig.Port, envConfig.Port)

	if err := <-errChan; err != nil {
		log.Fatal(err)
	}
}
