package mapper

import (
	"go_src/internal/application/common"
	"go_src/internal/transport/api/dto/response"
)

func ToTokenResponse(token *common.TokenResult) response.TokenResponse {
	return response.TokenResponse{
		Token: token.Token,
	}
}
