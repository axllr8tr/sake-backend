package sake_api_v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/axllr8tr/sake-backend/internal/api/common"
	"github.com/axllr8tr/sake-backend/internal/core/user"
)

func initPersonal() {
	// Available without auth
	sake_api.Handle("POST /api/v2/personal/signup", createUser)
	sake_api.Handle("POST /api/v2/personal/token/get", getToken)

	// Requiring auth
	sake_api.HandleAuth("GET /api/v2/personal/token/test", testToken)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	signupRequest := struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}{}

	signupResponse := struct {
		UserID string `json:"uid"`
	}{}

	err := json.NewDecoder(r.Body).Decode(&signupRequest)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	uid, err := sake_user.Signup(signupRequest.Username, signupRequest.Email, signupRequest.Password)
	if err != nil {
		sake_api.WriteTextResponse(w, 403, "Cannot create account\r\n")
		return
	}

	signupResponse.UserID = strconv.FormatInt(uid, 10)

	err = json.NewEncoder(w).Encode(&signupResponse)
	if err != nil {
		sake_api.WriteTextResponse(w, 500, "Internal error\r\n")
		return
	}
	return
}

func getToken(w http.ResponseWriter, r *http.Request) {
	loginRequest := struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{}

	loginResponse := struct {
		UserID  string `json:"uid"`
		Token   string `json:"token"`
		Refresh string `json:"refresh"`
	}{}

	err := json.NewDecoder(r.Body).Decode(&loginRequest)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	token, refresh, userID, err := sake_user.Login(loginRequest.Email, loginRequest.Password)
	if err != nil {
		sake_api.WriteTextResponse(w, 403,
			fmt.Sprintf("Login failed: %v\r\n", err),
		)
		return
	}

	loginResponse.Token = string(token)
	loginResponse.Refresh = string(refresh)
	loginResponse.UserID = strconv.FormatInt(userID, 10)

	err = json.NewEncoder(w).Encode(&loginResponse)
	if err != nil {
		sake_api.WriteTextResponse(w, 500, "Internal error\r\n")
		return
	}
	return
}

func testToken(w http.ResponseWriter, r *http.Request) {
	sake_api.WriteTextResponse(w, 200, "Token is valid!\r\n")
	return
}
