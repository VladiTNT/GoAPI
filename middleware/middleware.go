package middleware

import (
	"net/http"
	"slices"
)

// MiddlewareFunc is a middleware function.
type MiddlewareFunc func(next http.Handler) http.Handler

// Wrap wraps several middlewares and makes one middleware. We use slices.Backward so that the
// top level middlewares in the stack wrap those below them (which makes more sense :>).
func Wrap(mm ...MiddlewareFunc) MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		for _, m := range slices.Backward(mm) {
			next = m(next)
		}
		return next
	}
}
