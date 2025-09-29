package req

import (
	"github.com/go-playground/validator/v10"
)

func Validate[T any](body T) error {
	return validator.New().Struct(body)
}
