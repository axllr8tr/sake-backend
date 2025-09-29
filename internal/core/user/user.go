package sake_user

import (
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
  "github.com/axllr8tr/whylog"

	"github.com/axllr8tr/sake-backend/internal/core/common"
  "github.com/axllr8tr/sake-backend/internal/logging"
	"github.com/axllr8tr/sake-backend/internal/db"
)

const (
	MinPasswordLength = 6
	MaxPasswordSize   = 72
)

func PasswordOk(password string) bool {
	if (len([]byte(password)) > MaxPasswordSize) || (len(password) < MinPasswordLength) {
		return false
	}
	return true
}

func Username(userID int64) string {
	var username string
	err := sake_db.MetaQRow("SELECT username FROM users_core WHERE user_id=$1", userID).Scan(&username)
	if err != nil {
    logging.User.Logf(whylog.TraceLevel, "Failed to get username for UserID %d: %v", userID, err)
		return ""
	}
	return username
}

func ID(username string) int64 {
	var userID int64
	err := sake_db.MetaQRow("SELECT user_id FROM users_core WHERE username=$1", username).Scan(&userID)
	if err != nil {
    logging.User.Logf(whylog.TraceLevel, "Failed to get UserID for username %.3s...: %v", username, err)
		return -1
	}
	return userID
}

func IDFromEmail(email string) int64 {
	var userID int64
	err := sake_db.MetaQRow("SELECT user_id FROM users_core WHERE email=$1", email).Scan(&userID)
	if err != nil {
    logging.User.Logf(whylog.TraceLevel, "Failed to get UserID for email %.3s...: %v", email, err)
		return -1
	}
	return userID
}

func emailTaken(email string) bool {
	err := sake_db.MetaQRow("SELECT NULL FROM users_core WHERE email=$1", email).Scan()
	if err == pgx.ErrNoRows {
    logging.User.Logf(whylog.TraceLevel, "Email %.3s... does not exist in the DB", email)
		return false
	}
  if err != nil {
    logging.User.Logf(whylog.TraceLevel, "When processing email %.3s...: %v", email, err)
	  return true
  }

	return true
}

func usernameTaken(username string) bool {
	err := sake_db.MetaQRow("SELECT NULL FROM users_core WHERE username=$1", username).Scan()
	if err == pgx.ErrNoRows {
    logging.User.Logf(whylog.TraceLevel, "Username %.3s... does not exist in the DB", username)
		return false
	}
  if err != nil {
    logging.User.Logf(whylog.TraceLevel, "When processing username %.3s...: %v", username, err)
	  return true
  }

	return true
}

func Create(email string, passwordHash string, special int16, flags int64, flags2 int64, created_at int64, username string) error {
  logging.User.Logf(whylog.TraceLevel, "Trying to create new user with email %.3s... and username %.3s...", email, username)
	userID := sake_core.Snowflake()
	_, err := sake_db.MetaQuery(
		"insert into users_core "+
			"(user_id, email, hash,         spec,    flags, flags2, created,    dummy, username) "+
			"values "+
			"($1,      $2,    $3,           $4,      $5,    $6,     $7,         9320,  $8);",
		userID, email, passwordHash, special, flags, flags2, created_at, username,
	)
  if err != nil {
    logging.User.Logf(whylog.WarnLevel, "Failed to create user account with UserID %d: %v", userID, err)
    return err
  }

  logging.User.Logf(whylog.InfoLevel, "User created successfully and assigned UserID %d", userID)
	return nil
}

func Delete(userID int64) error {
  logging.User.Logf(whylog.TraceLevel, "Trying to delete user with UserID %d", userID)
  _, err := sake_db.MetaExec("DELETE FROM user_tokens WHERE user_id = $1", userID)
	if err != nil {
    logging.User.Logf(whylog.WarnLevel, "Failed to clear user tokens for %d: %v", userID, err)
		return err
	}
  _, err = sake_db.MetaExec("DELETE FROM user_profiles WHERE user_id = $1", userID)
	if err != nil {
    logging.User.Logf(whylog.WarnLevel, "Failed to clear user profile for %d: %v", userID, err)
		return err
	}
	_, err = sake_db.MetaExec("DELETE FROM users_core WHERE user_id = $1", userID) // This was dysfunctional all that time. Too bad.
	if err != nil {
    logging.User.Logf(whylog.WarnLevel, "Failed to delete user account for %d: %v", userID, err)
		return err
	}
  logging.User.Logf(whylog.InfoLevel, "User with UserID %d deleted successfully", userID)
	return nil
}

func ValidateLogin(email string, password string) (int64, bool) {
  logging.User.Logf(whylog.TraceLevel, "Trying to log on as user %.3s...", email)
	userID := IDFromEmail(email)
	if userID == -1 { // no such user
    logging.User.Logf(whylog.TraceLevel, "Login attempt for %.3s... returned NoID", email)
		return 0, false
	}

	var passwordHash string
	err := sake_db.MetaQRow("SELECT hash FROM users_core WHERE user_id=$1;", userID).Scan(&passwordHash)
	if err != nil { // no password
    logging.User.Logf(whylog.WarnLevel, "Failed to get password hash for %.3s... with UserID %d: %v", email, userID, err)
		return 0, false
	}

	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)) // <- idiot!
	if err == nil {                                                             // password is correct
    logging.User.Logf(whylog.InfoLevel, "User %.3s... with UserID %d logged on successfully", email, userID)
		return userID, true
	}

	return 0, false // password is not correct
}

func Signup(username string, email string, password string) (int64, error) {
  logging.User.Logf(whylog.TraceLevel, "Trying to signup with username %.3s... and email %3s...", username, email)
	if username == "" || email == "" || password == "" {
    logging.User.Logf(whylog.TraceLevel, "Signup failed: username, email, or password are empty")
		return 0, errors.New("One or more required fields don't have values")
	}

	if usernameTaken(username) || emailTaken(email) {
    logging.User.Logf(whylog.TraceLevel, "Signup failed: username or email are taken")
		return 0, errors.New("An account using either the same email address or username already exists")
	}

	passwordOk := PasswordOk(password)
	if !passwordOk {
    logging.User.Logf(whylog.TraceLevel, "Signup failed: password not withing limits (got %d bytes)", len(password))
		return 0, errors.New(
			fmt.Sprintf("Invalid password, make sure it's at least %d characters long and no larger than %d bytes in size", MinPasswordLength, MaxPasswordSize),
		)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
    logging.User.Logf(whylog.WarnLevel, "Signup failed: bcrypt: %v", err)
		return 0, errors.New("Please try a different password")
	}
	uid := sake_core.Snowflake()
	err = Create(email, string(passwordHash), 0, 1, 0, time.Now().Unix(), username)

	if err != nil {
    logging.User.Logf(whylog.WarnLevel, "Signup for user %d failed: %v", uid, err)
		return 0, errors.New("Failed to create user")
	}
	return uid, nil
}
