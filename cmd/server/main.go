package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"todo-sap-onboarding/internal/handlers"
)

func main() {
	const PORT = 8080

	errChan := make(chan error)
	ready := make(chan struct{})

	http.HandleFunc("/", handlers.HelloHandler)

	go func() {
		fmt.Print("Server is starting ... ")
		close(ready)
		errChan <- http.ListenAndServe("localhost:"+strconv.Itoa(PORT), nil)
	}()

	<-ready
	fmt.Println("done!")
	fmt.Println("Http server is listening on port " + strconv.Itoa(PORT))
	if err := <-errChan; err != nil {
		log.Fatal(err)
	}
}
