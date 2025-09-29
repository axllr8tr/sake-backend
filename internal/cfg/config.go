package sake_cfg

import (
	"encoding/json"
	"os"

	"github.com/axllr8tr/whylog"
	"github.com/axllr8tr/sake-backend/internal/logging"
)

// -> configs/database.json
var DatabaseConfig DatabaseConfig_t
const databaseConfigPath = "configs/database.json"

// -> configs/public.json
var PublicConfig PublicConfig_t
const publicConfigPath = "configs/public.json"

// -> configs/server.json
var ServerConfig ServerConfig_t
const serverConfigPath = "configs/server.json"

// -> <environment>
var Debug bool
const debugVariableName = "SAKE_DEBUG"

///

type DatabaseConfig_t struct {
	MetaConnect string `json:"meta"`
}

type PublicConfig_t struct {
	Display struct {
		Name         string   `json:"name"`
		Description  string   `json:"description"`
		Tagline      string   `json:"tagline"`
		LogoURL      string   `json:"logo"`
		AccentColors []string `json:"accent_colors"`
	} `json:"display"`

	Metadata struct {
		Name         string          `json:"name"`
		FQDN         []string        `json:"fqdn"`
		AbuseContact string          `json:"abuse"`
		TermsURL     string          `json:"tos"`
		RulesURL     string          `json:"rules"`
		Flags        map[string]bool `json:"flags"`
		Tags         []string        `json:"tags"`
		AttestID     string          `json:"attest"`
	} `json:"meta"`
}

type ServerConfig_t struct {
	Server struct {
		Port uint16 `json:"http_port"`
	} `json:"server"`
}

///

func Initialize() error {
	st, err := os.ReadFile(databaseConfigPath)
	if err != nil {
		return err
	}

	err = json.Unmarshal(st, &DatabaseConfig)
	if err != nil {
		return err
	}

	st, err = os.ReadFile(publicConfigPath)
	if err != nil {
		return err
	}

	err = json.Unmarshal(st, &PublicConfig)
	if err != nil {
		return err
	}

	st, err = os.ReadFile(serverConfigPath)
	if err != nil {
		return err
	}

	err = json.Unmarshal(st, &ServerConfig)
	if err != nil {
		return err
	}

  _, Debug = os.LookupEnv(debugVariableName)
  if Debug {
    logging.DefaultMinLevel = whylog.TraceLevel
  }

	return nil
}
