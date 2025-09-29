package sake_http_server

import (
	"net/http"
	"strconv"

	"github.com/axllr8tr/whylog"
	"github.com/rs/cors"
	"github.com/axllr8tr/sake-backend/internal/cfg"
	"github.com/axllr8tr/sake-backend/internal/logging"
	"github.com/axllr8tr/sake-backend/internal/web/routing"
)

func Server() {
	serverAddr := ":" + strconv.Itoa(int(sake_cfg.ServerConfig.Server.Port))

	allowedOrigins := fqdnsToOrigins(sake_cfg.PublicConfig.Metadata.FQDN)
	logging.Web.Logf(whylog.DebugLevel, "Allowing these origins for requests: %v", allowedOrigins)

	var corsMiddleware = cors.New(
		cors.Options{
			AllowedOrigins:   allowedOrigins,
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "PATCH"},
			AllowCredentials: true,
			AllowedHeaders: []string{
				"X-Sake-UID", "Authorization", "Content-Type", // basically anything
				"hx-boosted", "hx-history-restore-request", "hx-prompt", "hx-request", "hx-target", "hx-trigger", "hx-trigger-name", "hx-current-url", // HTMX
			},
			OptionsPassthrough: false,
			Debug:              false,
		},
	)

	server := http.Server{
		Addr:    serverAddr,
		Handler: corsMiddleware.Handler(&sake_routing.MainRouter), // XXX: CORS will apply to anything, including WebSocket connection initiation.
		// Not sure if that's a good thing or not, but I do remember it causing some trouble in the old codebase...
	}

	logging.Web.Logf(whylog.InfoLevel, "Listening and serving HTTP on %s", serverAddr)
	logging.Web.Logf(whylog.InfoLevel, "If the server does not crash, then it is all good to go! Go play around with the API... or something")

  logging.Web.Logf(whylog.CritLevel, "Server: fatal: %v", server.ListenAndServe())
}

///

// XXX: It might not be a good idea to allow any FQDN be an allowed origin on every port.
func fqdnsToOrigins(fqdns []string) []string {
	origins := []string{}
	for _, fqdn := range fqdns {
		origins = append(origins, "http://"+fqdn)
		origins = append(origins, "https://"+fqdn)
		origins = append(origins, "http://"+fqdn+":*")
		origins = append(origins, "https://"+fqdn+":*")
	}
	return origins
}
