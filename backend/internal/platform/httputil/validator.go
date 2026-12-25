package httputil

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		if name == "" {
			return fld.Name
		}
		return name
	})
	return v
}

// ValidateStruct valida s usando las etiquetas validate y devuelve un AppError 422 si falla.
func ValidateStruct(s any) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var valErrs validator.ValidationErrors
	if !errors.As(err, &valErrs) {
		return BadRequest("Estructura de datos inválida")
	}

	fieldErrors := make(map[string]string, len(valErrs))
	for _, fe := range valErrs {
		fieldErrors[fe.Field()] = formatValidationMessage(fe)
	}

	return UnprocessableEntity("Error de validación en los datos enviados", fieldErrors)
}

func formatValidationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "Este campo es obligatorio"
	case "email":
		return "Debe ser un correo electrónico válido"
	case "min":
		return fmt.Sprintf("Debe tener un mínimo de %s", fe.Param())
	case "max":
		return fmt.Sprintf("Debe tener un máximo de %s", fe.Param())
	case "gt":
		return fmt.Sprintf("Debe ser mayor que %s", fe.Param())
	case "gte":
		return fmt.Sprintf("Debe ser mayor o igual que %s", fe.Param())
	case "lt":
		return fmt.Sprintf("Debe ser menor que %s", fe.Param())
	case "lte":
		return fmt.Sprintf("Debe ser menor o igual que %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("Debe ser uno de los valores permitidos: %s", fe.Param())
	case "uuid":
		return "Debe ser un UUID válido"
	default:
		return fmt.Sprintf("No cumple con la regla '%s'", fe.Tag())
	}
}
