package domainerror

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	domainuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/domain/user"
)

type Problem struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Status    int    `json:"status"`
	Timestamp string `json:"timestamp"`
}

func WriteError(w http.ResponseWriter, err error) {
	statusCode, problem := ToProblem(err)
	write(w, statusCode, problem)
}

func WriteInvalidRequest(w http.ResponseWriter, message string) {
	problem := Problem{
		Code:      "invalid-user",
		Message:   message,
		Status:    http.StatusBadRequest,
		Timestamp: time.Now().UTC().String(),
	}
	write(w, http.StatusBadRequest, problem)
}

func ToProblem(err error) (int, Problem) {
	var joinedError interface {
		Unwrap() []error
	}
	if errors.As(err, &joinedError) {
		return internalError(err)
	}

	now := time.Now().UTC().String()

	switch {
	case errors.Is(err, domainuser.ErrUserNotFound):
		return http.StatusNotFound, Problem{
			Code:      "user-not-found",
			Message:   err.Error(),
			Status:    http.StatusNotFound,
			Timestamp: now,
		}
	case errors.Is(err, domainuser.ErrInvalidUser):
		return http.StatusBadRequest, Problem{
			Code:      "invalid-user",
			Message:   err.Error(),
			Status:    http.StatusBadRequest,
			Timestamp: now,
		}
	default:
		return internalError(err)
	}
}

func internalError(err error) (int, Problem) {
	return http.StatusInternalServerError, Problem{
		Code:      "internal-error",
		Message:   err.Error(), // для дебага во время обучения!!!
		Status:    http.StatusInternalServerError,
		Timestamp: time.Now().UTC().String(),
	}
}

func write(
	w http.ResponseWriter,
	statusCode int,
	body any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(body)
}
