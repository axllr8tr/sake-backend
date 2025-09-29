package sake_api_v2

import (
  "github.com/axllr8tr/sake-backend/internal/logging"
	"github.com/axllr8tr/sake-backend/internal/api/common"
	"github.com/axllr8tr/sake-backend/internal/web/ws"
)

func Initialize() {
	logging.Debug("Initializing APIv2")
	initCore()
	initPersonal()
	initMessages()
	initChannels()
	initPeers()
	initProfiles()
	////
	sake_ws.Initialize()
	sake_api.HandleRaw("/api/v2/ws", sake_ws.HandleWebSocketConnection)
}
