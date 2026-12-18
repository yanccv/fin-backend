package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func init() {
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return fld.Name
		}
		return name
	})
	validate.RegisterValidation("name", func(fl validator.FieldLevel) bool {
		re := regexp.MustCompile(`^[a-zA-ZñÑÁÉÍÓÚÀÈÌÒÙÂÊÎÔÛáéíóúàèìòùâêîôû\s]+$`)
		return re.MatchString(fl.Field().String())
	})
}

const defaultMaxBodyBytes = 10 << 20 // 10 MB

type APIResponse struct {
	Success bool              `json:"success"`
	Data    interface{}        `json:"data,omitempty"`
	Message string            `json:"message,omitempty"`
	Errors  map[string]string `json:"errors,omitempty"`
	Token   string            `json:"token,omitempty"`
	Total   int               `json:"total,omitempty"`
}

func respondJSON(w http.ResponseWriter, status int, resp interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Warn("failed to encode JSON response", "error", err)
	}
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, APIResponse{
		Success: false,
		Message: message,
	})
}

func respondSuccess(w http.ResponseWriter, data interface{}) {
	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    data,
	})
}

func respondSuccessMsg(w http.ResponseWriter, message string) {
	respondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: message,
	})
}

func decodeJSON(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(nil, r.Body, defaultMaxBodyBytes)
	return json.NewDecoder(r.Body).Decode(v)
}

func decodeJSONWithLimit(r *http.Request, v interface{}, maxBytes int64) error {
	defer r.Body.Close()
	r.Body = http.MaxBytesReader(nil, r.Body, maxBytes)
	return json.NewDecoder(r.Body).Decode(v)
}

func handleValidationError(w http.ResponseWriter, err error) {
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		respondError(w, http.StatusBadRequest, "Datos Inválidos")
		return
	}

	fieldErrs := make(map[string]string)
	for _, fe := range ve {
		jsonTag := fe.Field()
		fieldErrs[jsonTag] = validationMessage(jsonTag, fe.Tag(), fe.Param())
	}

	if len(fieldErrs) > 4 {
		respondJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "Datos Inválidos",
		})
		return
	}

	respondJSON(w, http.StatusBadRequest, APIResponse{
		Success: false,
		Errors:  fieldErrs,
	})
}

func validationMessage(field, tag, param string) string {
	switch tag {
	case "required":
		return "El campo '" + field + "' es requerido"
	case "email":
		return "El campo '" + field + "' debe ser un correo electrónico válido"
	case "min":
		return "El campo '" + field + "' debe tener al menos " + param + " caracteres"
	case "max":
		return "El campo '" + field + "' debe tener máximo " + param + " caracteres"
	case "name":
		return "El campo '" + field + "' solo permite caracteres alfabéticos, acentos y espacios"
	default:
		return "El campo '" + field + "' no es válido"
	}
}
