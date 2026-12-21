package validator

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/simakhin-dev/personal-website/pkg/response"
)

var validate = validator.New()

func init() {
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name, _, _ := strings.Cut(fld.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
}

func Validate(data any) []response.ValidationErrorResponse {
	validationErr := validate.Struct(data)
	if validationErr == nil {
		return nil
	}

	var fieldErrors validator.ValidationErrors
	if !errors.As(validationErr, &fieldErrors) {
		return []response.ValidationErrorResponse{{
			Message: "invalid request",
		}}
	}

	res := make([]response.ValidationErrorResponse, 0, len(fieldErrors))
	for _, fieldError := range fieldErrors {
		field := fieldError.Field()
		res = append(res, response.ValidationErrorResponse{
			Field:   field,
			Tag:     fieldError.Tag(),
			Value:   fmt.Sprintf("%v", fieldError.Value()),
			Message: fmt.Sprintf("field %q failed validation: %s", field, fieldError.Tag()),
		})
	}
	return res
}
