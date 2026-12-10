// Package validate checks request structs using `validate` tags
// (github.com/go-playground/validator) and returns a 422 apperr with one
// readable message per field, keyed by the field's JSON name.
//
//	type PostInput struct {
//		Title string `json:"title" validate:"required,max=255"`
//	}
package validate

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/kazemmdev/gok/apperr"
)

var v = newValidator()

func newValidator() *validator.Validate {
	val := validator.New(validator.WithRequiredStructEnabled())
	val.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.Split(f.Tag.Get("json"), ",")[0]
		if name == "-" {
			return ""
		}
		if name == "" {
			return f.Name
		}
		return name
	})
	return val
}

// Engine returns the underlying validator, for registering custom rules.
func Engine() *validator.Validate { return v }

// Struct validates s. It returns nil or an *apperr.Error with status 422.
func Struct(s any) error {
	err := v.Struct(s)
	if err == nil {
		return nil
	}
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return apperr.BadRequest("invalid input").Wrap(err)
	}
	fields := map[string]string{}
	for _, fe := range verrs {
		key := fe.Namespace()
		if i := strings.Index(key, "."); i >= 0 {
			key = key[i+1:] // drop the struct name
		}
		if _, seen := fields[key]; !seen {
			fields[key] = message(fe)
		}
	}
	return apperr.Validation(fields)
}

func message(fe validator.FieldError) string {
	p := fe.Param()
	switch fe.Tag() {
	case "required", "required_if", "required_with", "required_without":
		return "is required"
	case "max":
		if isText(fe) {
			return fmt.Sprintf("must be at most %s characters", p)
		}
		return "must be at most " + p
	case "min":
		if isText(fe) {
			return fmt.Sprintf("must be at least %s characters", p)
		}
		return "must be at least " + p
	case "len":
		return "must be exactly " + p + " long"
	case "email":
		return "must be a valid email address"
	case "url":
		return "must be a valid URL"
	case "uuid", "uuid4":
		return "must be a valid UUID"
	case "oneof":
		return "must be one of: " + strings.ReplaceAll(p, " ", ", ")
	case "gt":
		return "must be greater than " + p
	case "gte":
		return "must be at least " + p
	case "lt":
		return "must be less than " + p
	case "lte":
		return "must be at most " + p
	case "numeric", "number":
		return "must be a number"
	}
	return "is invalid"
}

func isText(fe validator.FieldError) bool {
	k := fe.Kind()
	return k == reflect.String
}
