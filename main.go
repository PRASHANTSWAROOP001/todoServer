package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/PRASHANTSWAROOP001/todoServer/internal/todo"
)

func main(){
	mux := http.NewServeMux();
	todoHandler := todo.NewHandler()
	mux.Handle("/todos", http.HandlerFunc(todoHandler.HandleTodos))

	fmt.Println("🚀 Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
