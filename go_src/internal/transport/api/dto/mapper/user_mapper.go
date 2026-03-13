package mapper

import (
	"go_src/internal/application/common"
	"go_src/internal/transport/api/dto/response"
)

func ToUserResponse(user *common.UserResult) response.UserResponse {
	return response.UserResponse{
		ID:        user.ID,
		FullName:  user.FullName,
		Email:     user.Email,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func ToUserListResponse(users []*common.UserResult, total int64) *response.ListUserResponse {
	resp := make([]response.UserResponse, 0, len(users))
	for _, user := range users {
		resp = append(resp, ToUserResponse(user))
	}
	return &response.ListUserResponse{
		Users: resp,
		Total: total,
	}
}
