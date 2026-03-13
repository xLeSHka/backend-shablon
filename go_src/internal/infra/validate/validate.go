package validate

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/mold/v4"
	"github.com/go-playground/mold/v4/modifiers"
	"github.com/go-playground/validator/v10"

	"go_src/internal/domain/entities"
)

func NewConform() (*mold.Transformer, error) {
	conform := modifiers.New()
	return conform, nil
}

func NewValidate() (*validator.Validate, error) {
	validate := validator.New()
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			name = strings.SplitN(fld.Tag.Get("query"), ",", 2)[0]
		}
		if name == "" || name == "-" {
			name = strings.SplitN(fld.Tag.Get("param"), ",", 2)[0]
		}

		if name == "-" {
			return ""
		}
		return name
	})
	return validate, nil
}

func ParseValidationError(err error) error {
	var invalidValidationError *validator.InvalidValidationError
	if errors.As(err, &invalidValidationError) {
		return &entities.DomainError{
			Err:     entities.ErrInvalidValue,
			Message: err.Error(),
		}
	}
	var validateErrs validator.ValidationErrors
	builder := strings.Builder{}
	if errors.As(err, &validateErrs) {
		for _, err := range validateErrs {
			field := err.Field()
			builder.WriteString(fmt.Sprintf("field: %s\tissue: %s\trejected value: %v\n", field, err.Error(), err.Value()))

		}
	}
	return &entities.DomainError{
		Err:     entities.ErrInvalidValue,
		Message: builder.String(),
	}
}
