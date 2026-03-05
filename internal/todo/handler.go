package todo

import (
	"encoding/json"
	"errors"
	"fmt"

	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/sigwaldostepan/go-todo/internal/httputil"
)

type TodoHandler interface {
	GetTodos(http.ResponseWriter, *http.Request)
	GetTodoByID(http.ResponseWriter, *http.Request)
	CreateTodo(http.ResponseWriter, *http.Request)
	UpdateTodo(http.ResponseWriter, *http.Request)
	DeleteTodo(http.ResponseWriter, *http.Request)
}

type todoHandlerImpl struct {
	repo     TodoRepository
	validate *validator.Validate
}

const reqBodyLimit = 1048576

func (h *todoHandlerImpl) GetTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := h.repo.FindMany()
	if err != nil {
		msg := fmt.Sprintf("Failed to get todos, %v", err)
		apiErr := httputil.NewInternalServerError(msg)

		httputil.SendError(w, apiErr)
		return
	}

	resp := httputil.NewOKResponse("", todos)
	httputil.SendResponse(w, resp)
}

func (h *todoHandlerImpl) GetTodoByID(w http.ResponseWriter, r *http.Request) {
	reqID := r.PathValue("id")
	ID, err := strconv.Atoi(reqID)
	if err != nil {
		apiErr := httputil.NewBadRequestError("ID must be a number")

		httputil.SendError(w, apiErr)
		return
	}

	todo, err := h.repo.FindByID(ID)
	if err != nil {
		var apiErr *httputil.APIError

		if errors.Is(err, ErrNotFound) {
			msg := fmt.Sprintf("Todo with ID %d not found", ID)
			apiErr = httputil.NewNotFoundError(msg)
		} else {
			apiErr = httputil.NewBadRequestError(err.Error())
		}

		httputil.SendError(w, apiErr)
		return
	}

	resp := httputil.NewOKResponse("", todo)
	httputil.SendResponse(w, resp)
}

func (h *todoHandlerImpl) CreateTodo(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	r.Body = http.MaxBytesReader(w, r.Body, reqBodyLimit)

	var createTodoDTO CreateTodoDTO
	err := json.NewDecoder(r.Body).Decode(&createTodoDTO)
	if err != nil {
		apiErr := httputil.NewInternalServerError("Error decoding payload")
		httputil.SendError(w, apiErr)
		return
	}

	err = createTodoDTO.Validate(h.validate)
	if err != nil {
		apiErr := httputil.NewBadRequestError(err.Error())
		httputil.SendError(w, apiErr)
		return
	}

	res, err := h.repo.Create(createTodoDTO)
	if err != nil {
		apiErr := httputil.NewBadRequestError(err.Error())
		httputil.SendError(w, apiErr)
		return
	}

	resp := httputil.NewCreatedResponse("Todo created", res)
	httputil.SendResponse(w, resp)
}

func (h *todoHandlerImpl) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	reqID := r.PathValue("id")
	ID, err := strconv.Atoi(reqID)
	if err != nil {
		apiErr := httputil.NewBadRequestError("ID must be a number")
		httputil.SendError(w, apiErr)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, reqBodyLimit)

	var updateTodoDTO UpdateTodoDTO
	err = json.NewDecoder(r.Body).Decode(&updateTodoDTO)
	if err != nil {
		apiResp := httputil.NewInternalServerError("Error decoding payload")
		httputil.SendError(w, apiResp)
		return
	}

	err = updateTodoDTO.Validate(h.validate)
	if err != nil {
		apiErr := httputil.NewBadRequestError(err.Error())
		httputil.SendError(w, apiErr)
		return
	}

	err = h.repo.Update(ID, updateTodoDTO)
	if err != nil {
		var apiErr *httputil.APIError

		if errors.Is(err, ErrNotFound) {
			apiErr = httputil.NewNotFoundError("Todo not found")
		} else {
			apiErr = httputil.NewInternalServerError(err.Error())
		}

		httputil.SendError(w, apiErr)
		return
	}

	resp := httputil.NewOKResponse("Todo updated", nil)
	httputil.SendResponse(w, resp)
}

func (h *todoHandlerImpl) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	reqID := r.PathValue("id")
	ID, err := strconv.Atoi(reqID)
	if err != nil {
		apiErr := httputil.NewBadRequestError("ID must be a number")
		httputil.SendError(w, apiErr)
		return
	}

	err = h.repo.Delete(ID)
	if err != nil {
		var apiErr *httputil.APIError

		if errors.Is(err, ErrNotFound) {
			apiErr = httputil.NewNotFoundError("Todo not found")
		} else {
			apiErr = httputil.NewInternalServerError(err.Error())
		}

		httputil.SendError(w, apiErr)
		return
	}

	resp := httputil.NewOKResponse("Todo deleted", nil)
	httputil.SendResponse(w, resp)
}

func NewTodoHandler(repo TodoRepository, validate *validator.Validate) TodoHandler {
	return &todoHandlerImpl{repo: repo, validate: validate}
}
