package request

import (
	"context"

	"go_src/internal/application/command"
)

type LoginRequest struct {
	Email    string `json:"email" mod:"trim" validate:"required,lte=254"`
	Password string `json:"password" mod:"trim" validate:"required,lte=72,gte=8"`
}

func (r *LoginRequest) ToAuthLoginCommand(ctx context.Context) (*command.LoginCommand, error) {
	return &command.LoginCommand{
		Ctx:      ctx,
		Email:    r.Email,
		Password: r.Password,
	}, nil
}
