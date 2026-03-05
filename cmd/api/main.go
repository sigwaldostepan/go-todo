package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/sigwaldostepan/go-todo/config"
	"github.com/sigwaldostepan/go-todo/internal/middleware"
	"github.com/sigwaldostepan/go-todo/internal/todo"

	_ "github.com/lib/pq"
)

func main() {
	env := config.LoadEnv()
	dbConn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		env.DBHost,
		env.DBPort,
		env.DBUser,
		env.DBPassword,
		env.DBName,
	)

	db, err := sql.Open("postgres", dbConn)
	if err != nil {
		log.Fatalf("Failed to connect database: %s", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %s", err)
	}

	validate := validator.New()

	todoRepository := todo.NewTodoRepository(db)
	todoHandler := todo.NewTodoHandler(todoRepository, validate)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", todoHandler.GetTodos)
	mux.HandleFunc("GET /todos/{id}", todoHandler.GetTodoByID)
	mux.HandleFunc("POST /todos", todoHandler.CreateTodo)
	mux.HandleFunc("PUT /todos/{id}", todoHandler.UpdateTodo)
	mux.HandleFunc("DELETE /todos/{id}", todoHandler.DeleteTodo)

	server := http.Server{
		Addr:    fmt.Sprintf(":%d", env.AppPort),
		Handler: middleware.LoggerMiddleware(mux),
	}

	log.Printf("Server running on port %d\n", env.AppPort)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("Server error %s", err)
	}

}
