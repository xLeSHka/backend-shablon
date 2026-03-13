package request

import (
	"context"

	"github.com/google/uuid"

	"go_src/internal/application/command"
	"go_src/internal/application/query"
	"go_src/internal/domain/entities"
)

type CreateUserRequest struct {
	Email    string `json:"email" mod:"trim" validate:"required,lte=254"`
	Password string `json:"password" mod:"trim" validate:"required,lte=72,gte=8"`
	FullName string `json:"full_name" mod:"trim" validate:"required,lte=200,gte=2"`
	Role     string `json:"role" mod:"trim" validate:"required"`
}

func (req *CreateUserRequest) ToCreateUserCommand(ctx context.Context) (*command.CreateUserCommand, error) {
	return &command.CreateUserCommand{
		Ctx:      ctx,
		Email:    req.Email,
		Password: req.Password,
		FullName: req.FullName,
		Role:     entities.UserRole(req.Role),
	}, nil
}

type UpdateMeRequest struct {
	Role     string `json:"role" mod:"trim" validate:"omitempty"`
	FullName string `json:"full_name" mod:"trim" validate:"omitempty,lte=200,gte=2"`
	Email    string `json:"email" mod:"trim" validate:"omitempty,lte=254"`
	Password string `json:"password" mod:"trim" validate:"omitempty,lte=72,gte=8"`
}

func (req *UpdateMeRequest) ToUpdateUserCommand(id uuid.UUID, ctx context.Context) (*command.UpdateUserCommand, error) {
	if _, ok := entities.Roles[entities.UserRole(req.Role)]; !ok && req.Role != "" {
		return nil, &entities.DomainError{
			Message: "Role not allowed",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateUserCommand{
		Ctx:      ctx,
		ID:       id,
		FullName: req.FullName,
		Email:    req.Email,
		Role:     entities.UserRole(req.Role),
		Password: req.Password,
	}, nil
}

type UpdateUserRequest struct {
	SpecifiedRequest
	Role     string `json:"role" mod:"trim" validate:"omitempty"`
	FullName string `json:"full_name" mod:"trim" validate:"omitempty,lte=200,gte=2"`
	Email    string `json:"email" mod:"trim" validate:"omitempty,lte=254"`
	Password string `json:"password" mod:"trim" validate:"omitempty,lte=72,gte=8"`
}
type UpdateUserRoleRequest struct {
	SpecifiedRequest
	Role string `json:"role" mod:"trim" validate:"required"`
}

func (req *UpdateUserRoleRequest) ToUpdateUserRoleCommand(ctx context.Context) (*command.UpdateUserRoleCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	if _, ok := entities.Roles[entities.UserRole(req.Role)]; !ok && req.Role != "" {
		return nil, &entities.DomainError{
			Message: "Role not allowed",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateUserRoleCommand{
		Ctx:  ctx,
		Role: entities.UserRole(req.Role),
		ID:   id,
	}, nil
}

func (req *UpdateUserRequest) ToUpdateUserCommand(ctx context.Context) (*command.UpdateUserCommand, error) {
	id, err := uuid.Parse(req.ID)
	if err != nil {
		return nil, &entities.DomainError{
			Message: "invalid user id",
			Err:     entities.ErrInvalidValue,
		}
	}
	if _, ok := entities.Roles[entities.UserRole(req.Role)]; !ok && req.Role != "" {
		return nil, &entities.DomainError{
			Message: "Role not allowed",
			Err:     entities.ErrInvalidValue,
		}
	}
	return &command.UpdateUserCommand{
		Ctx:      ctx,
		ID:       id,
		FullName: req.FullName,
		Role:     entities.UserRole(req.Role),
		Email:    req.Email,
		Password: req.Password,
	}, nil
}

type GetAllUsersRequest struct {
	PaginationRequest
	Role string `json:"-" query:"role" mod:"trim" validate:"omitempty"`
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
		Role: req.Role,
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
