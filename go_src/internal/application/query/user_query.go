package query

import (
	"context"

	"github.com/google/uuid"

	"go_src/internal/application/common"
)

type GetAllUserQuery struct {
	Ctx  context.Context
	Page *int
	Size *int
	Role string
}
type GetAllUserQueryResult struct {
	Result []*common.UserResult
	Total  int64
}
type GetUserByIDQuery struct {
	Ctx context.Context
	ID  uuid.UUID
}
type GetUserByIDQueryResult struct {
	Result *common.UserResult
}
type GetUserByEmailQuery struct {
	Ctx   context.Context
	Email string
}
type GetUserByEmailQueryResult struct {
	Result *common.UserResult
}
