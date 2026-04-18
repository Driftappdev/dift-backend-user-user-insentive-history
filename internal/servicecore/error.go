package servicecore

import "dift_userinfo_go/user-incentive-history-service/internal/wrapper"

func NewServiceError(code string, status int, message string) *wrapper.BaseError {
	return wrapper.NewBaseError(code, status, message)
}
