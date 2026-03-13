package interfaces

import (
	"go_src/internal/application/command"
	"go_src/internal/application/query"
)

type UserService interface {
	UpdateUser(userCommand *command.UpdateUserCommand) (*command.UpdateUserCommandResult, error)
	GetUserByID(userQuery *query.GetUserByIDQuery) (*query.GetUserByIDQueryResult, error)
	GetAllUser(query *query.GetAllUserQuery) (*query.GetAllUserQueryResult, error)
	GetUserByEmail(userQuery *query.GetUserByEmailQuery) (*query.GetUserByEmailQueryResult, error)
}
