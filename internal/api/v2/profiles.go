package sake_api_v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/axllr8tr/sake-backend/internal/api/common"
	"github.com/axllr8tr/sake-backend/internal/core/profiles"
	sake_user "github.com/axllr8tr/sake-backend/internal/core/user"
	"github.com/axllr8tr/sake-backend/internal/web/middleware"
)

// Formatted profile structure shall also include the user's handle/username to make everything easier for the devs making frontend (me)
type formattedProfile struct {
	ProfileID string `json:"profile_id"`
	UserID    string `json:"user_id"`
	//
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	//
	UserBio      string `json:"user_bio"`
	UserStatus   string `json:"user_status"`
	UserActivity int16  `json:"user_activity"`
	//
	UserTitle  string `json:"user_title"`
	TitleColor string `json:"title_color"` // NOTE: Initially, I've wanted to use actual values for colors, but that's too hard to implement on frontend (read: I am lazy to do that)
	//
	NameColor   string `json:"nick_color"`
	BannerColor string `json:"banner_color"`
	MiscColor1  string `json:"misc_color_0"`
	MiscColor2  string `json:"misc_color_1"`
	//
	AvatarID string `json:"avatar_id"`
}

func hexColor(colorRaw int32) string {
	return fmt.Sprintf("#%06x", colorRaw)
}

func unhexColor(colorHex string) int32 {
	valid := strings.HasPrefix(colorHex, "#")
	if !valid {
		return 0
	}

	colorUnparsed := strings.TrimPrefix(colorHex, "#")
	colorParsed, err := strconv.ParseInt(colorUnparsed, 16, 32)
	if err != nil {
		return 0
	}

	return int32(colorParsed & 0xffffff)
}

///

func initProfiles() {
	// Requiring auth
	sake_api.HandleAuth("GET /api/v2/profiles/{profid}", profileByID)
	sake_api.HandleAuth("POST /api/v2/profiles", createProfile)
	sake_api.HandleAuth("PUT /api/v2/profiles", updateProfile)
	sake_api.HandleAuth("DELETE /api/v2/profiles", deleteProfile)
}

func profileByID(w http.ResponseWriter, r *http.Request) {
	profileIdUnparsed := r.PathValue("profid")
	profileID, err := strconv.ParseInt(profileIdUnparsed, 10, 64)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	profileRaw, err := sake_profiles.Profile(profileID)
	if err != nil {
		sake_api.WriteTextResponse(w, 404, "No such profile\r\n")
		return
	}

	profileFormatted := formattedProfile{
		ProfileID:    strconv.FormatInt(profileRaw.ProfileID, 10),
		UserID:       strconv.FormatInt(profileRaw.UserID, 10),
		Username:     sake_user.Username(profileRaw.UserID),
		DisplayName:  profileRaw.DisplayName,
		UserBio:      profileRaw.UserBio,
		UserStatus:   profileRaw.UserStatus,
		UserActivity: profileRaw.UserActivity,
		UserTitle:    profileRaw.UserTitle,
		TitleColor:   profileRaw.UserTitle,
		NameColor:    hexColor(profileRaw.NameColor),
		BannerColor:  hexColor(profileRaw.BannerColor),
		MiscColor1:   hexColor(profileRaw.MiscColor1),
		MiscColor2:   hexColor(profileRaw.MiscColor2),
		AvatarID:     strconv.FormatInt(profileRaw.AvatarID, 10),
	}

	err = json.NewEncoder(w).Encode(profileFormatted)
	if err != nil {
		w.WriteHeader(500)
		sake_api.WriteTextResponse(w, 500, "Internal error\r\n")
		return
	}
	return
}

func createProfile(w http.ResponseWriter, r *http.Request) {
	profileRequest := formattedProfile{}
	profileResponse := struct {
		ProfileID string `json:"profile_id"`
	}{}

	userID := r.Context().Value(sake_middleware.AuthUserID)

	err := json.NewDecoder(r.Body).Decode(&profileRequest)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	profileRequest.UserID = strconv.FormatInt(userID.(int64), 10)
	profileRequest.ProfileID = profileRequest.UserID

	avatarID, err := strconv.ParseInt(profileRequest.AvatarID, 10, 64)
	if err != nil {
		avatarID = -1
	}

	err = sake_profiles.CreateProfile(
		userID.(int64),
		profileRequest.DisplayName,
		profileRequest.UserBio,
		profileRequest.UserStatus,
		0,
		"",
		0xffffff,
		unhexColor(profileRequest.NameColor),
		unhexColor(profileRequest.BannerColor),
		unhexColor(profileRequest.MiscColor1),
		unhexColor(profileRequest.MiscColor2),
		avatarID,
	)
	if err != nil {
		sake_api.WriteTextResponse(w, 403, "Cannot create profile\r\n")
		return
	}

	profileResponse.ProfileID = strconv.FormatInt(userID.(int64), 10)

	w.WriteHeader(201) // Created
	err = json.NewEncoder(w).Encode(profileResponse)
	if err != nil {
		sake_api.WriteTextResponse(w, 500, "Internal error\r\n")
		return
	}
	return
}

func updateProfile(w http.ResponseWriter, r *http.Request) {
	profileRequest := formattedProfile{}

	userID := r.Context().Value(sake_middleware.AuthUserID)

	err := json.NewDecoder(r.Body).Decode(&profileRequest)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	profileRequest.UserID = strconv.FormatInt(userID.(int64), 10)
	profileRequest.ProfileID = profileRequest.UserID

	avatarID, err := strconv.ParseInt(profileRequest.AvatarID, 10, 64)
	if err != nil {
		avatarID = -1
	}

	err = sake_profiles.Update(
		userID.(int64),
		sake_profiles.ProfileType{
			UserID:      userID.(int64),
			ProfileID:   userID.(int64),
			DisplayName: profileRequest.DisplayName,
			UserBio:     profileRequest.UserBio,
			UserStatus:  profileRequest.UserStatus,
			NameColor:   unhexColor(profileRequest.NameColor),
			BannerColor: unhexColor(profileRequest.BannerColor),
			MiscColor1:  unhexColor(profileRequest.MiscColor1),
			MiscColor2:  unhexColor(profileRequest.MiscColor2),
			AvatarID:    avatarID,
		},
	)
	if err != nil { // Attempt to create new profile in the place of *hopefully* non-existent one
		err = sake_profiles.CreateProfile(
			userID.(int64),
			profileRequest.DisplayName,
			profileRequest.UserBio,
			profileRequest.UserStatus,
			0,
			"",
			0xffffff,
			unhexColor(profileRequest.NameColor),
			unhexColor(profileRequest.BannerColor),
			unhexColor(profileRequest.MiscColor1),
			unhexColor(profileRequest.MiscColor2),
			avatarID,
		)
		if err != nil {
			sake_api.WriteTextResponse(w, 403, "Cannot update profile\r\n")
			return
		}
		w.WriteHeader(204) // No Content
		return
	}
	w.WriteHeader(204) // No Content
	return
}

func deleteProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(sake_middleware.AuthUserID)
	err := sake_profiles.Delete(userID.(int64))
	if err != nil {
		sake_api.WriteTextResponse(w, 403, "Cannot delete profile\r\n")
		return
	}
	w.WriteHeader(204) // No Content
	return
}
