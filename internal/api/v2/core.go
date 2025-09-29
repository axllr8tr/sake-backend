package sake_api_v2

import (
	"encoding/json"
	"net/http"

	"github.com/axllr8tr/sake-backend/internal/api/common"
	"github.com/axllr8tr/sake-backend/internal/cfg"
)

func initCore() {
	sake_api.Handle("GET /api/v2/core/instance", instanceInfo)
}

func instanceInfo(w http.ResponseWriter, r *http.Request) {
	instanceResponse := sake_cfg.PublicConfig
	err := json.NewEncoder(w).Encode(instanceResponse)
	if err != nil {
		sake_api.WriteTextResponse(w, 500, "Internal error\r\n")
		return
	}
	return
}
