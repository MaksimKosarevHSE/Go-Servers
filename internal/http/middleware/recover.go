package middleware

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/MaksimKosarevHSE/go-simple-servers/internal/http/domainerror"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func Recover(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writer, wrapped := w.(chimiddleware.WrapResponseWriter)
			if !wrapped {
				writer = chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			}
			defer func() {
				value := recover()
				if value == nil {
					return
				}
				if value == http.ErrAbortHandler {
					panic(value)
				}

				logger.ErrorContext(r.Context(), "panic recovered", "panic", value, "stack", string(debug.Stack()))
				if writer.Status() == 0 {
					domainerror.WriteError(writer, errors.New("internal server error"))
				}
			}()
			next.ServeHTTP(writer, r)
		})
	}
}
