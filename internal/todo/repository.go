package todo

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type TodoRepository interface {
	FindMany() ([]Todo, error)
	FindByID(ID int) (Todo, error)
	Create(payload CreateTodoDTO) (Todo, error)
	Update(ID int, payload UpdateTodoDTO) error
	Delete(ID int) error
}

var ErrNotFound = errors.New("Record not found")

type todoRepositoryImpl struct {
	db *sql.DB
}

func (r *todoRepositoryImpl) FindMany() ([]Todo, error) {
	var data []Todo

	query := `
		SELECT id, title, is_done, created_at
		FROM todos
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return data, err
	}
	defer rows.Close()

	for rows.Next() {
		var todo Todo

		err := rows.Scan(&todo.ID, &todo.Title, &todo.IsDone, &todo.CreatedAt)
		if err != nil {
			return data, err
		}

		data = append(data, todo)
	}

	return data, nil
}

func (r *todoRepositoryImpl) FindByID(ID int) (Todo, error) {
	var todo Todo

	query := `
		SELECT id, title, is_done, created_at
		FROM todos
		WHERE id = $1
	`

	row := r.db.QueryRow(query, ID)
	err := row.Scan(&todo.ID, &todo.Title, &todo.IsDone, &todo.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Todo{}, ErrNotFound
		}

		return Todo{}, err
	}

	return todo, nil
}

func (r *todoRepositoryImpl) Create(payload CreateTodoDTO) (Todo, error) {
	createdTodo := Todo{
		Title:  payload.Title,
		IsDone: false,
	}

	query := `
		INSERT INTO todos (title, is_done)
		VALUES ($1, $2) 
		RETURNING id
	`

	err := r.db.QueryRow(query, payload.Title, false).Scan(&createdTodo.ID)
	if err != nil {
		return Todo{}, err
	}

	return createdTodo, nil
}

func (r *todoRepositoryImpl) Update(ID int, payload UpdateTodoDTO) error {
	var setClause []string
	var args []any
	argID := 1

	// setClause = ["title = $1"]
	// args = ["Title from payload"]
	if payload.Title != nil {
		setClause = append(setClause, fmt.Sprintf("title = $%d", argID))
		args = append(args, *payload.Title)
		argID++
	}

	// setClause = ["title = $1", "is_done = $2"]
	// args = ["Title from payload", true/false]
	if payload.IsDone != nil {
		setClause = append(setClause, fmt.Sprintf("is_done = $%d", argID))
		args = append(args, *payload.IsDone)
		argID++
	}

	if len(setClause) == 0 {
		return errors.New("no field provided for update")
	}

	setQuery := strings.Join(setClause, ", ")
	args = append(args, ID)

	query := fmt.Sprintf("UPDATE todos SET %s WHERE id = $%d", setQuery, argID)

	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *todoRepositoryImpl) Delete(ID int) error {
	query := "DELETE FROM todos WHERE id = $1"
	res, err := r.db.Exec(query, ID)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func NewTodoRepository(db *sql.DB) TodoRepository {
	return &todoRepositoryImpl{db: db}
}
