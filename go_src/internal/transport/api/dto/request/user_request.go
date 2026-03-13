package request

import (
	"context"

	"github.com/google/uuid"

	"go_src/internal/application/command"
	"go_src/internal/application/query"
	"go_src/internal/domain/entities"
)

type UpdateMeRequest struct {
	FullName string `json:"full_name" mod:"trim" validate:"omitempty,lte=200,gte=2"`
	Email    string `json:"email" mod:"trim" validate:"omitempty,lte=254"`
	Password string `json:"password" mod:"trim" validate:"omitempty,lte=72,gte=8"`
}

func (req *UpdateMeRequest) ToUpdateUserCommand(id uuid.UUID, ctx context.Context) (*command.UpdateUserCommand, error) {

	return &command.UpdateUserCommand{
		Ctx:      ctx,
		ID:       id,
		FullName: req.FullName,
		Email:    req.Email,
		Password: req.Password,
	}, nil
}

type UpdateUserRequest struct {
	SpecifiedRequest
	FullName string `json:"full_name" mod:"trim" validate:"omitempty,lte=200,gte=2"`
	Email    string `json:"email" mod:"trim" validate:"omitempty,lte=254"`
	Password string `json:"password" mod:"trim" validate:"omitempty,lte=72,gte=8"`
}

func (req *UpdateUserRequest) ToUpdateUserCommand(ctx context.Context) (*command.UpdateUserCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateUserCommand{
		Ctx:      ctx,
		ID:       id,
		FullName: req.FullName,
		Email:    req.Email,
		Password: req.Password,
	}, nil
}

type GetAllUsersRequest struct {
	PaginationRequest
}
type PaginationRequest struct {
	Page *int `json:"-" query:"page" validate:"omitempty,gte=0"`
	Size *int `json:"-" query:"size" validate:"omitempty,gte=1,lte=100"`
}

func (req *GetAllUsersRequest) ToGetAllUserQuery(ctx context.Context) (*query.GetAllUserQuery, error) {
	return &query.GetAllUserQuery{
		Ctx:  ctx,
		Page: req.Page,
		Size: req.Size,
	}, nil
}

type SpecifiedRequest struct {
	ID string `json:"-" param:"id" mod:"trim" validate:"required"`
}

func (req *SpecifiedRequest) ToGetUserByIDQuery(ctx context.Context) (*query.GetUserByIDQuery, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &query.GetUserByIDQuery{
		Ctx: ctx,
		ID:  id,
	}, nil
}
