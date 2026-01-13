package comment

import (
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)
type AddCommentPayload struct{
	TodoID uuid.UUID `param:"id" validate:"required,uuid"`
	Content string `json:"content" validate:"required,min=1,max=1000"`
}

func(p* AddCommentPayload) Validate() error{
	validate:=validator.New()
	return validate.Struct(p)
}
type GetCommentsByTodoIDPayload struct{
	TodoID uuid.UUID `param:"id" validate:"required,uuid"`

}
func (p*GetCommentsByTodoIDPayload) Validate() error{
	validate:=validator.New()
	return validate.Struct(p)
}
type UpdateCommentByPayload struct{
	ID uuid.UUID `param:"id" validate:"required,uuid"`
	Content string `json:"content" validate:"required,min=1,max=1000"`
}
func(p*UpdateCommentByPayload) Validate() error{
	validate:=validator.New()
	return validate.Struct(p)
}
type DeletCommentPayload struct{
	ID uuid.UUID `param:"id" validate:"required,uuid"`
}

func(p*DeletCommentPayload) Validate() error{
	validate:=validator.New()
	return validate.Struct(p)
}