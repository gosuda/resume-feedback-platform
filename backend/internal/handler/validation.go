package handler

import (
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ValidationErrors map[string]string

func (v ValidationErrors) HasErrors() bool {
	return len(v) > 0
}

func (v ValidationErrors) ToMap() map[string]interface{} {
	result := make(map[string]interface{})
	for k, val := range v {
		result[k] = val
	}
	return result
}

type Validator struct {
	errors ValidationErrors
}

func NewValidator() *Validator {
	return &Validator{
		errors: make(ValidationErrors),
	}
}

func (v *Validator) Required(field, value, message string) *Validator {
	if strings.TrimSpace(value) == "" {
		v.errors[field] = message
	}
	return v
}

func (v *Validator) MinLength(field, value string, min int, message string) *Validator {
	if utf8.RuneCountInString(value) < min {
		v.errors[field] = message
	}
	return v
}

func (v *Validator) MaxLength(field, value string, max int, message string) *Validator {
	if utf8.RuneCountInString(value) > max {
		v.errors[field] = message
	}
	return v
}

func (v *Validator) Email(field, value, message string) *Validator {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(value) {
		v.errors[field] = message
	}
	return v
}

func (v *Validator) URL(field, value, message string) *Validator {
	if value == "" {
		return v
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		v.errors[field] = message
	}
	return v
}

func (v *Validator) UUID(field, value, message string) *Validator {
	if _, err := uuid.Parse(value); err != nil {
		v.errors[field] = message
	}
	return v
}

func (v *Validator) OneOf(field, value string, allowed []string, message string) *Validator {
	for _, a := range allowed {
		if value == a {
			return v
		}
	}
	v.errors[field] = message
	return v
}

func (v *Validator) Custom(field string, valid bool, message string) *Validator {
	if !valid {
		v.errors[field] = message
	}
	return v
}

func (v *Validator) Errors() ValidationErrors {
	return v.errors
}

func (v *Validator) HasErrors() bool {
	return v.errors.HasErrors()
}

func (v *Validator) Validate(c echo.Context) error {
	if v.HasErrors() {
		ValidationError(c, "Validation failed", v.errors.ToMap())
		return echo.ErrBadRequest // Return non-nil error to stop handler execution
	}
	return nil
}

func ParseUUID(c echo.Context, param string) (uuid.UUID, error) {
	idStr := c.Param(param)
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil, BadRequest(c, "Invalid "+param+" format")
	}
	return id, nil
}

func BindAndValidate(c echo.Context, req interface{}) error {
	if err := c.Bind(req); err != nil {
		return BadRequest(c, "Invalid request body")
	}
	return nil
}
