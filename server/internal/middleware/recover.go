// AI-generated: panic recovery that answers with the JSON error contract.

package middleware

import (
	"lensamity/internal/apierr"
	"log/slog"
	"net/http"
	"runtime/debug"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}
			slog.ErrorContext(r.Context(), "panic recovered",
				"method", r.Method, "path", r.URL.Path, "panic", rec, "stack", string(debug.Stack()))
			apierr.Write(w, apierr.Internal)
		}()

		next.ServeHTTP(w, r)
	})
}
