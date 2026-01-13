package todo

import (
	"time"

"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type CreatePayload struct{
	Title string `json:"title" validate:"required,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=1000"`//if client didnt send any value then leave it it is not neccessary
	Priority *Priority `json:'priority" validate:"omitempty,oneof=low medium high"`
	DueDate *time.Time `json:"dueDate"`
	ParentTodoID *uuid.UUID `json:"parentTodoId" validate:"omitempty,uuid"`
	CategoryID *uuid.UUID `json:"categoryId" validate:"omitempty,uuid"`
	Metadata *Metadata `json:"metadata"`


}
func (p *CreatePayload) Validate() error{
	validate:=validator.New()
	return validate.Struct(p)
}
 type UpdateTodoPayload struct{
	ID uuid.UUID `param:"id" validate:"required,uuid"`
	Title *string `json:"title" validate:"omitempty,min=1,max=255"`
	Description *string `json:"description" validate:"omitempty,max=1000"`
	Status *Status `json:"status" validate:"omitempty,oneof=draft active completed archived"`
	Priority *Priority `json:"priroity" validate:"omitempty,oneof=low medium high"`
	DueDate *time.Time `json:"dueDate"`
	ParentTodoID *uuid.UUID `json:"parentTodoID" validate:"omitempty,uuid"`
	CategoryID *uuid.UUID `json:"categoryId" validate:"omitempty,uuid"`
	Metadata *Metadata `json:"metadata"`
 }
 func (p*UpdateTodoPayload) validate() error{
	validate:=validator.New()
	return validate.Struct(p)
 }


type GetTodosQuery struct{
	Page *int `query:"page" validate:"omitempty,min=1"`
	Limit *int `query:"limit" validate:"omitempty,min=1,max=100"`
	Sort *string `query:"sort" validate:"omitempty,oneof=created_at updated_at title priority"`
	Order *string `query:"order" validate:"omitempty,oneof=asc desc"`
	Status *Status `query:"status" validate:"omitempty,min=1"`
Priority *Priority `query:"priority" validate:"omitempty,oneof=draft active completed archived"`
CategoryID *uuid.UUID `query:"categoryId" validate:"omitempty,uuid"`
ParentTodoID *uuid.UUID `query:"parentTodoId" validate:"omitempty,uuid"`
DueFrom *time.Time`query:"dueFrom"`
DueTO *time.Time `query:"dueTo"`
Overdue *bool `query:"overdue"`
Completed *bool `query:"completed"`
}
func (q*GetTodosQuery) Validate() error{
	validate:=validator.New()
	if err:=validate.Struct(q); err!=nil{
		return err
	}
	if q.Page==nil{
		defaultpage:=1
		q.Page=&defaultpage
	}
	if q.Limit==nil{
		defaultLimit:=20
		q.Limit=&defaultLimit
	}
	if q.Sort ==nil{
		defaultSort:="created_at"
		q.Sort=&defaultSort
	}
	if q.Order==nil{
		defaultOrder:="desc"
		q.Order=&defaultOrder
	}
	return nil

}

type GetTodoByTDPayload struct{
	ID uuid.UUID `param:"id" validate:"required,uuid"`
}
func(p *GetTodoByTDPayload) Validate() error{
	validate:=validator.New()
	return validate.Struct(p)
}

type DeleteTodoPayload struct{
	ID  uuid.UUID `param:"id" validate:"required,uuid"`
 }
 func(p*DeleteTodoPayload) Validate() error{
	validate:=validator.New()
	return validate.Struct(p)
 }
 type GetTodoStatsPayload struct{

 }

func(p *GetTodoStatsPayload) Validate() error{
	return nil
}
