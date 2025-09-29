package sake_startup

import (
	"os"

	"github.com/axllr8tr/whylog"

	"github.com/axllr8tr/sake-backend/internal/api"
	"github.com/axllr8tr/sake-backend/internal/cfg"
	"github.com/axllr8tr/sake-backend/internal/core/common"
	"github.com/axllr8tr/sake-backend/internal/db"
	"github.com/axllr8tr/sake-backend/internal/logging"
	"github.com/axllr8tr/sake-backend/internal/web/server"
)

func Commence() {
	err := sake_cfg.Initialize()
  logging.InitLoggers()

  logging.Log(whylog.NoticeLevel, "Starting up...")
  defer logging.Log(whylog.NoticeLevel, "Shutting down...")

	if err != nil {
    logging.Logf(whylog.CritLevel, "Config: %v", err)
    os.Exit(1)
	}

	err = sake_db.Initialize()
	if err != nil {
    logging.Logf(whylog.CritLevel, "DB: %v", err)
    os.Exit(1)
	}

	err = sake_core.InitSnowflake()
	if err != nil {	
    logging.Logf(whylog.CritLevel, "Snowflake: %v", err)
    os.Exit(1)
	}

	sake_api.Initialize()

	sake_http_server.Server()
}
