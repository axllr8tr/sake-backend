package sake_user

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"time"

  "github.com/axllr8tr/whylog"

	"github.com/axllr8tr/sake-backend/internal/core/common"
  "github.com/axllr8tr/sake-backend/internal/logging"
	"github.com/axllr8tr/sake-backend/internal/db"
)

const (
	tokenSize            = 48    // in bytes
	DefaultTokenLifetime = 86400 // in seconds
)

func TokenBinary() ([]byte, error) {
	token := make([]byte, tokenSize)
	_, err := rand.Read(token)
	if err != nil {
    logging.Logf(whylog.WarnLevel, "Failed to generate token: %v", err)
		return nil, err
	}
	return token, nil
}

func TokenAndHash() ([]byte, []byte, error) { // returns token, then hash, and error if not nil
	token, err := TokenBinary()
	hash := sha256.Sum256(token)
	digest := sake_core.Base64(hash[:])
	b64 := sake_core.Base64(token)
	if err != nil {
    logging.Logf(whylog.WarnLevel, "Failed to generate token+hash pair: %v", err)
		return nil, nil, err
	}
	return b64, digest, nil
}

func checkHash(data []byte, hashBase64 []byte) bool {
	hash := sake_core.Bytes(hashBase64)
	dataHash := sha256.Sum256(data)
	return bytes.Equal(hash, dataHash[:])
}

func Token(uid int64, valid_thru int64) ([]byte, []byte, error) { // returns main token and refresh token
	secretToken, secretHash, err := TokenAndHash()
	if err != nil {
		return nil, nil, err
	}

	refreshToken, refreshHash, err := TokenAndHash()
	if err != nil {
		return nil, nil, err
	}

	_, err = sake_db.MetaQuery(
		"INSERT INTO user_tokens "+
			"(user_id, secret, flags, valid_thru, secret_refresh) " +
			"VALUES " +
			"($1, $2, 1, $3, $4)",
		uid, string(secretHash), valid_thru, string(refreshHash),
	)
	if err != nil {
    logging.Logf(whylog.WarnLevel, "Failed to insert tokens for user with UserID %d into the DB: %v", uid, err)
		return nil, nil, err
	}

	return secretToken, refreshToken, nil
}

func TokenDefault(uid int64) ([]byte, []byte, error) {
	return Token(uid, time.Now().Unix()+DefaultTokenLifetime)
}

func Login(email string, password string) ([]byte, []byte, int64, error) {
	uid, valid := ValidateLogin(email, password)
	if !valid {
    logging.User.Logf(whylog.TraceLevel, "Password doesn't match user with UserID %d and email %.3s", uid, email)
		return nil, nil, 0, errors.New("Invalid login details")
	}
	token, refresh, err := TokenDefault(uid)
	return token, refresh, uid, err
}

func ValidateToken(uid int64, token []byte) bool {
	_uid_discard := int64(0)

	tokenBytes := sake_core.Bytes(token)
	tokenHash := sha256.Sum256(tokenBytes)
	tokenDigest := sake_core.Base64(tokenHash[:])

	err := sake_db.MetaQRow(
		"select user_id from user_tokens "+
			"where user_id=$1 and secret=$2 and valid_thru>$3 and flags!=0",
		uid, tokenDigest, time.Now().Unix(),
	).Scan(&_uid_discard)

	if err == nil {
		return true
	}

  logging.Logf(whylog.TraceLevel, "Token verification for user with UserID %d failed: %v", uid, err)
	return false
}

func RefreshToken(uid int64, token []byte, refresh []byte, refresh_duration int64) ([]byte, error) {
	valid := ValidateToken(uid, token)
	if !valid {
		return nil, errors.New("Invalid token")
	}

	tokenBytes := sake_core.Bytes(token)
	refreshBytes := sake_core.Bytes(refresh)

	tokenHash := sha256.Sum256(tokenBytes)
	tokenDigest := sake_core.Base64(tokenHash[:])

	refreshHash := sha256.Sum256(refreshBytes)
	refreshDigest := sake_core.Base64(refreshHash[:])
	refreshDest := []byte{}

	err := sake_db.MetaQRow(
		"SELECT secret_refresh FROM user_tokens "+
			"WHERE user_id=$1 AND secret=$2 AND secret_refresh=$3",
		uid, string(tokenDigest), string(refreshDigest),
	).Scan(&refreshDest)

	if err != nil || !bytes.Equal(refreshDigest, refreshDest) {
    logging.Logf(whylog.TraceLevel, "Refresh token verification for user with UserID %d failed: %v", uid, err)
		return nil, err
	}

	newRefresh, newRefreshHash, err := TokenAndHash()

	if err != nil {
    logging.Logf(whylog.WarnLevel, "Failed to generate new refresh tokens for user with UserID %d: %v", uid, err)
		return nil, err
	}

	_, err = sake_db.MetaExec(
		"UPDATE user_tokens "+
			"SET valid_thru=$1, "+
			"secret_refresh=$2 "+
			"WHERE secret_refresh=$3",
		time.Now().Unix()+refresh_duration,
		newRefreshHash, refreshDest,
	)

	if err != nil {
    logging.Logf(whylog.WarnLevel, "Failed to refresh tokens for user with UserID %d: %v", uid, err)
		return nil, err
	}

	return newRefresh, nil
}

func RevokeAll(uid int64, token []byte) {
	valid := ValidateToken(uid, token)
	if !valid {
		return
	}
  _, err := sake_db.MetaExec(
		"DELETE FROM user_tokens "+
			"WHERE user_id=$1",
		uid, // Was also dysfunctional the entire time...
	)
  if err != nil {
    logging.Logf(whylog.WarnLevel, "Failed to revoke all tokens for user with UserID %d: %v", uid, err)
  }
}
