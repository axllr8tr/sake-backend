package sake_api

import (
	"net/http"

  "github.com/axllr8tr/whylog"

	"github.com/axllr8tr/sake-backend/internal/logging"
	"github.com/axllr8tr/sake-backend/internal/web/middleware"
	"github.com/axllr8tr/sake-backend/internal/web/routing"
)

// NOTE: Now all api request responses bear the Content-Type of `application/json`, regardless of the actual content being sent.
// That is okay because errors will be written with overriden headers.
// UPDATE 2025-03-03: Nuh-uh, for some reason the override thing does not work :(

func Handle(route string, handler http.HandlerFunc) {
	logging.Web.Logf(whylog.TraceLevel, "Added handler for \"%s\"", route)
	hnd := sake_middleware.JSONContentType(handler)
  logger := sake_middleware.LoggerPre(hnd)
	sake_routing.MainRouter.HandleFunc(
		route,
		logger.ServeHTTP,
	)
}

func HandleAuth(route string, handler http.HandlerFunc) {
	logging.Web.Logf(whylog.TraceLevel, "Added auth+handler for \"%s\"", route)
	auth := sake_middleware.IsAuthenticated(handler)
	hnd := sake_middleware.JSONContentType(auth)
  logger := sake_middleware.LoggerPre(hnd)
	sake_routing.MainRouter.HandleFunc(
		route,
		logger.ServeHTTP,
	)
}

func HandleRaw(route string, handler http.HandlerFunc) {
	logging.Web.Logf(whylog.TraceLevel, "Added raw handler for \"%s\"", route)
	sake_routing.MainRouter.HandleFunc(route, handler)
}

func WriteTextResponse(w http.ResponseWriter, status int, text string) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(status)
	w.Write([]byte(text))
}
