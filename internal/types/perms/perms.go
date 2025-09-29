package perms

/*
  These permissions may be applied to:
  * Members of group chats or standalone channels, in which case:
    - EditChannels is unused
  * Guild members (or their roles)
  * Guild channels, in which case:
    - Administrator-level permissions are not applied
    - Any actions related to users for the *entire* guild are not allowed (kick/ban)
    - Permissions are applied to specific members or roles
  * Private message channels, in which case everyone has OwnerPerms
*/
const (
	// Regular perms
	ViewChannel  int64 = 1 << 0 // If set to 0 on a standalone channel, the user is essentially banned from there
	ReadMessages int64 = 1 << 1
	SendMessages int64 = 1 << 2
	SendFiles    int64 = 1 << 3
	SendMedia    int64 = 1 << 4 // Allow embedding; If SendFiles is 0, then size of may be limited
	// Moderator-level perms
	DeleteMessages int64 = 1 << 32
	PurgeMessages  int64 = 1 << 33
	KickUsers      int64 = 1 << 34
	BanUsers       int64 = 1 << 35
	MuteUsers      int64 = 1 << 36
	PinMessages    int64 = 1 << 37
	// High-power perms
	EditChannels int64 = 1 << 48
	// Administrator-level perms
	EditGuild     int64 = 1 << 56
	Administrator int64 = 1 << 62
	OwnerPerms    int64 = -(1 << 63)
)

func Normalize(perms int64) int64 {
	if perms&OwnerPerms != 0 {
		return 0x7fffffffffffffff
	}
	if perms&Administrator != 0 {
		return 0x7fffffffffffffff
	}
	return perms
}
