package todo

import (
	"github.com/go-playground/validator/v10"
	"github.com/sigwaldostepan/go-todo/internal/utils"
)

type CreateTodoDTO struct {
	Title string `json:"title" validate:"required" errorMsg:"Title is required"`
}

func (d *CreateTodoDTO) Validate(v *validator.Validate) error {
	return utils.ValidateFunc[CreateTodoDTO](*d, v)
}

type UpdateTodoDTO struct {
	Title  *string `json:"title" validate:"omitempty,min=1" errorMsg:"Title cannot be empty if provided"`
	IsDone *bool   `json:"is_done" validate:"omitempty" errorMsg:"is_done must be true/false"`
}

func (d *UpdateTodoDTO) Validate(v *validator.Validate) error {
	return utils.ValidateFunc[UpdateTodoDTO](*d, v)
}
