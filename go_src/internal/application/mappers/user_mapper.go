package mappers

import (
	"go_src/internal/application/common"
	"go_src/internal/domain/entities"
)

func NewUserResultFromEntity(entity *entities.User) *common.UserResult {
	if entity == nil {
		return nil
	}
	return &common.UserResult{
		ID:              entity.ID,
		Email:           entity.Email,
		NormalizedEmail: entity.NormalizedEmail,
		FullName:        entity.FullName,
		Role:            entity.Role,
		PasswordHash:    entity.PasswordHash,
		CreatedAt:       entity.CreatedAt,
		UpdatedAt:       entity.UpdatedAt,
	}
}
