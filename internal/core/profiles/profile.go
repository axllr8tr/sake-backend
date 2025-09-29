package sake_profiles

import (
	"errors"
  "github.com/axllr8tr/whylog"
	"github.com/axllr8tr/sake-backend/internal/db"
	"github.com/axllr8tr/sake-backend/internal/logging"
)

type ProfileType struct {
	// Example value:               // Column:
	ProfileID int64 `json:"profile_id"` // 11036625760944128            // profile_id
	UserID    int64 `json:"uid"`        // 11036625760944128            // uid

	DisplayName  string `json:"display_name"`  // "TheasIN"                    // display_name
	UserBio      string `json:"user_bio"`      // "Some guy making some stuff" // bio
	UserStatus   string `json:"user_status"`   // "Doing nothing"              // user_status
	UserActivity int16  `json:"user_activity"` // 1 (aka online)               // activity

	UserTitle  string `json:"user_title"`  // "Developer"                  // user_title
	TitleColor int32  `json:"title_color"` // 0xf03040                     // title_color

	NameColor   int32 `json:"nick_color"`   // 0xffd5da                     // color0
	BannerColor int32 `json:"banner_color"` // 0xff00ff                     // color1
	MiscColor1  int32 // color2
	MiscColor2  int32 // color3

	AvatarID int64 `json:"avatar_id"` // nil                          // avatar
}

func CreateProfile(userID int64, displayName string, bio string, status string, activity int16, title string,
	color_title int32, color_name int32, color_banner int32, color_misc0 int32, color_misc1 int32, avatar int64) error {
  logging.Profile.Logf(whylog.TraceLevel, "Trying to create profile with ID %d", userID)
	prid := userID
	ct, err := sake_db.MetaExec(
		"INSERT INTO user_profiles "+
			"(profile_id, user_id, display_name, user_status, activity, color0,     color1,       color2,      color3,      bio, user_title, title_color, avatar) "+
			"VALUES "+
			"($1,         $2,      $3,           $4,          $5,       $6,         $7,           $8,          $9,          $10, $11,        $12,         $13)",
		prid, userID, displayName, status, activity, color_name, color_banner, color_misc0, color_misc1, bio, title, color_title, avatar,
	)
	if err != nil || ct.RowsAffected() != 1 {
		return errors.New("Failed to create profile")
	}
	return nil

}

func CreateProfile_struct(profile *ProfileType) error {
	uid := profile.UserID
	name := profile.DisplayName
	bio := profile.UserBio
	stat := profile.UserStatus
	ttl := profile.UserTitle
	c_ttl := profile.TitleColor
	c_nm := profile.NameColor
	c_bn := profile.BannerColor
	pfp := profile.AvatarID
	return CreateProfile(uid, name, bio, stat, 0, ttl, c_ttl, c_nm, c_bn, 0, 0, pfp)
}

func Profile(userID int64) (*ProfileType, error) {
  logging.Profile.Logf(whylog.TraceLevel, "Trying to get profile with ID %d", userID)
	var ret ProfileType
	err := sake_db.MetaQRow(
		"SELECT "+
			"profile_id, user_id, display_name, user_status, activity, "+
			"color0, color1, color2, color3, "+
			"bio, user_title, title_color, avatar "+
			"FROM user_profiles "+
			"WHERE user_id=$1",
		userID,
	).Scan(
		&ret.ProfileID, &ret.UserID, &ret.DisplayName, &ret.UserStatus, &ret.UserActivity,
		&ret.NameColor, &ret.BannerColor, &ret.MiscColor1, &ret.MiscColor2,
		&ret.UserBio, &ret.UserTitle, &ret.TitleColor, &ret.AvatarID,
	)
	if err != nil {
    logging.Profile.Logf(whylog.TraceLevel, "Failed to get profile with ID %d: %v", userID, err)
		return nil, err
	}

  logging.Profile.Logf(whylog.TraceLevel, "Profile with ID %d found successfully", userID)
	return &ret, nil
}

func Delete(userID int64) error {
  logging.Profile.Logf(whylog.TraceLevel, "Trying to delete profile with ID %d", userID)
	ct, err := sake_db.MetaExec("DELETE FROM user_profiles WHERE user_id = $1", userID)
	if err != nil || ct.RowsAffected() != 1 {
    logging.Profile.Logf(whylog.WarnLevel, "Failed to delete profile with ID %d: %v", userID, err)
		return errors.New("Failed to delete profile")
	}

  logging.Profile.Logf(whylog.InfoLevel, "Profile with ID %d deleted successfully", userID)
	return nil
}

func (p *ProfileType) Delete() error {
	return Delete(p.UserID)
}

// PERF: Excessive DB writes when modifying just one parameter (like status or activity)!!
// Hope PostgreSQL can handle that just fine and not do the writes it doesn't need.
func Update(userID int64, newProfile ProfileType) error {
  logging.Profile.Logf(whylog.TraceLevel, "Trying to update profile with ID %d", userID)
	displayName := newProfile.DisplayName
	userStatus := newProfile.UserStatus
	userActivity := newProfile.UserActivity
	nameColor := newProfile.NameColor
	bannerColor := newProfile.BannerColor
	miscColor1 := newProfile.MiscColor1
	miscColor2 := newProfile.MiscColor2
	userBio := newProfile.UserBio
	userTitle := newProfile.UserTitle
	titleColor := newProfile.TitleColor
	avatarID := newProfile.AvatarID
	ct, err := sake_db.MetaExec(
		"UPDATE user_profiles "+
			"SET "+
			"display_name=$2, user_status=$3, activity=$4, color0=$5, color1=$6, color2=$7, color3=$8, bio=$9, user_title=$10, title_color=$11, avatar=$12 "+
			"WHERE user_id=$1 AND profile_id=$1",
		userID,
		displayName, userStatus, userActivity, nameColor, bannerColor, miscColor1, miscColor2, userBio, userTitle, titleColor, avatarID,
	)
	if err != nil || ct.RowsAffected() == 0 {
    logging.Profile.Logf(whylog.WarnLevel, "Failed to update profile with ID %d: %v", userID, err)
		return errors.New("Failed to update profile")
	}

  logging.Profile.Logf(whylog.InfoLevel, "Profile with ID %d updated successfully", userID)
	return nil
}

// SECURITY: If not handled properly, one just could put UserID of another person and change their profile (just like they can nuke it).
// Well, nothing I can do, just do checks in the API, I suppose
func (p *ProfileType) Update(newProfile ProfileType) error {
	return Update(p.UserID, newProfile)
}
