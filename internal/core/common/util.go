package sake_core

import (
  "github.com/axllr8tr/sake-backend/internal/db"
	"encoding/base64"
	"log"
)

///

const NoID int64 = -1

///

func Bytes(in []byte) []byte {
	var out []byte
	out, err := base64.URLEncoding.DecodeString(string(in))
	if err != nil {
		log.Printf("decode: %v", err)
	}
	return out
}

func Base64(in []byte) []byte {
	var out []byte
	out = []byte(base64.URLEncoding.EncodeToString(in))
	return out
}

/// The functions below are for things like deleted accounts to record that "yes, they have existed at some point"; To be used in the future!

func Existed(entID int64) bool {
  err := sake_db.MetaQRow("SELECT NULL FROM entities_archive WHERE entity_id=$1", entID).Scan()
  if err != nil {
    return false
  }
  return true
}

func Record(entID int64, entType int16) bool {
  _, err := sake_db.MetaExec("INSERT INTO entities_archive (entity_id, entity_type) VALUES ($1, $2)", entID, entType)
  if err != nil {
    return false
  }
  return true
}
