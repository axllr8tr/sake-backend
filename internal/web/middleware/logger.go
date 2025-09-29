package sake_middleware

import (
	"net/http"

	"github.com/axllr8tr/whylog"
	"github.com/axllr8tr/sake-backend/internal/logging"
)

func LoggerPre(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
      logging.Api.Logf(whylog.DebugLevel, "%s %s %s    (%s)", r.Method, r.URL.Path, r.Proto, r.RemoteAddr)
			next.ServeHTTP(w, r)
		},
	)
}
