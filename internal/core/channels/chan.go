package sake_channels

import (
	"errors"
	"fmt"

  "github.com/axllr8tr/whylog"

  "github.com/axllr8tr/sake-backend/internal/logging"
	"github.com/axllr8tr/sake-backend/internal/core/common"
	"github.com/axllr8tr/sake-backend/internal/core/messages"
	"github.com/axllr8tr/sake-backend/internal/db"
	"github.com/axllr8tr/sake-backend/internal/types/perms"
)

type ChannelType int

type Channel struct {
	ChanID       int64
	OwnerID      int64 // sake_core.NoID (-1) for DMs, where peers are the owners OR guilds, where no one really owns the *channel*. For groups and post channels, can be a UserID.
	Public       bool
	ChanType     ChannelType
	DefaultPerms int64
	Peers        []Peer
	Metadata     ChannelMetadata
}

type ChannelMetadata struct {
	Name   string
	Desc   string
	Avatar int64
}

const (
	PostChannel  ChannelType = 0xf0 // Telegram-style broadcast channel
	TextChannel  ChannelType = 0x00 // Discord-style text channel, can be standalone
	DMChannel    ChannelType = 0x01 // Identical to TextChannel, either of the peers can erase the conversation
	GroupChannel ChannelType = 0x02 // Identical to TextChannel, always private
)

const (
	GlobalDefaultPerms = perms.ReadMessages | perms.SendMessages | perms.SendFiles | perms.SendMedia | perms.ViewChannel
)

func FetchChannel(chanID int64) (Channel, error) {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to fetch channel with ID %d", chanID)
	var channel Channel
	err := sake_db.MetaQRow(
		"SELECT  "+
			"chan_id, owner, is_public, chan_type, default_perms "+
			"FROM channels "+
			"WHERE "+
			"chan_id=$1", chanID,
	).Scan(
		&channel.ChanID, &channel.OwnerID, &channel.Public, &channel.ChanType, &channel.DefaultPerms,
	)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch channel with ID %d: %v", chanID, err)
		return Channel{ChanID: sake_core.NoID}, err
	}
	peers, _ := channel.GetPeers()
	channel.Peers = peers
	meta, _ := GetMetadata(channel.ChanID)
	channel.Metadata = meta
  logging.Chan.Logf(whylog.TraceLevel, "Successfully fetched channel with ID %d", chanID)
	return channel, nil
}

func CreateChannel(owner int64, public bool, chanType ChannelType, defaultPerms int64) (int64, error) {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to create channel with owner ID %d and type %d", owner, chanType)
	chanid := sake_core.Snowflake()
	res, err := sake_db.MetaExec(
		"INSERT INTO "+
			"channels "+
			"(chan_id, owner, is_public, chan_type, default_perms) "+
			"VALUES "+
			"($1,      $2,    $3,        $4,        $5)",
		chanid, owner, public, chanType, defaultPerms,
	)
	if err != nil {
    logging.Chan.Logf(whylog.WarnLevel, "Failed to create channel with ID %d and owner ID %d: %v", chanid, owner, err)
		return 0, fmt.Errorf("Failed to create channel with ChanID %d: %v", chanid, err)
	}
	if res.RowsAffected() != 1 {
    logging.Chan.Logf(whylog.WarnLevel, "Failed to create channel with ID %d and owner ID %d: nothing has changed?", chanid, owner)
		return 0, errors.New("Failed to create channel -- RowsAffected is not equal to 1")
	}

	if owner != sake_core.NoID {
    logging.Chan.Logf(whylog.TraceLevel, "Good, channel ID %d's owner ID is not NoID, adding them in there...", chanid)
		channel := Channel{OwnerID: owner, Public: public, ChanType: chanType, DefaultPerms: defaultPerms}
		channel.AddPeer(owner)
	}
  logging.Chan.Logf(whylog.TraceLevel, "Successfully created channel with ID %d", chanid)
	return chanid, nil
}

func SetMetadata(chanID int64, name string, desc string) error {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to set metadata for channel with ID %d", chanID)
	res, err := sake_db.MetaExec(
		"INSERT INTO "+
			"channels_meta "+
			"(chan_id, display_name, description, avatar) "+
			"VALUES "+
			"($1,      $2,           $3,          -1)",
		chanID, name, desc,
	)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to set metadata for channel with ID %d: %v", chanID, err)
		return fmt.Errorf("Failed to set metadata for channel %d: %v", chanID, err)
	}
	if res.RowsAffected() != 1 {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to set metadata for channel with ID %d: nothing has changed?", chanID)
		return errors.New("Failed to set metadata -- RowsAffected is not equal to 1")
	}
  logging.Chan.Logf(whylog.TraceLevel, "Successfully set metadata for channel with ID %d", chanID)
	return nil
}

func GetMetadata(chanID int64) (ChannelMetadata, error) {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to get metadata for channel with ID %d", chanID)
	var metadata ChannelMetadata
	err := sake_db.MetaQRow(
		"SELECT  "+
			"display_name, description, avatar "+
			"FROM channels_meta "+
			"WHERE "+
			"chan_id=$1", chanID,
	).Scan(
		&metadata.Name, &metadata.Desc, &metadata.Avatar,
	)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch metadata for channel with ID %d: %v", chanID, err)
		return ChannelMetadata{}, err
	}
  logging.Chan.Logf(whylog.TraceLevel, "Successfully fetched metadata for channel with ID %d", chanID)
	return metadata, nil
}

func ClearChannel(chanID int64) error {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to purge all messages in channel with ID %d", chanID)
	_, err := sake_db.MetaExec(
		"DELETE FROM messages "+
			"WHERE "+
			"chan_id=$1",
		chanID,
	)
	if err != nil {
    logging.Chan.Logf(whylog.WarnLevel, "Failed to purge all messages in channel with ID %d: %v", chanID, err)
		return fmt.Errorf("Failed to clear channel with ChanID %d: %v", chanID, err)
	}
  logging.Chan.Logf(whylog.TraceLevel, "Successfully purged messages in channel with ID %d", chanID)
	return nil
}

func DeleteChannel(chanID int64) error {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to delete channel with ID %d", chanID)
	_, err := sake_db.MetaExec(
		"DELETE FROM channels "+
			"WHERE "+
			"chan_id=$1",
		chanID,
	)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to delete channel with ID %d: %v", chanID, err)
		return fmt.Errorf("Failed to delete channel with ChanID %d: %v", chanID, err)
	}
  logging.Chan.Logf(whylog.TraceLevel, "Successfully deleted channel with ID %d", chanID)
	return nil
}

func DestroyChannel(chanID int64) error {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to destroy channel with ID %d", chanID)
	err := ClearChannel(chanID)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to destroy channel with ID %d: %v", chanID, err)
		return err
	}

	err = DeleteChannel(chanID)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to destroy channel with ID %d: %v", chanID, err)
		return err
	}

  logging.Chan.Logf(whylog.TraceLevel, "Successfully destroyed channel with ID %d", chanID)
	return nil
}

func GetAllMessagesAfter(chanID int64, mesgID int64) ([]sake_messages.Message, error) {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to get messages with ID >= %d in channel with ID %d", mesgID, chanID)
	var ret []sake_messages.Message
	msgs, err := sake_db.MetaQuery(
		"SELECT "+
			"mesg_id, user_id, chan_id, mesg_content, mesg_type, ref "+
			"FROM messages WHERE chan_id=$1 AND mesg_id>=$2 ORDER BY mesg_id", chanID, mesgID,
	)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch any messages with ID >= %d in channel ID %d: %v", mesgID, chanID, err)
		return nil, fmt.Errorf("Failed to fetch any messages after %d for ChanID %d: %v", mesgID, chanID, err)
	}

  logging.Chan.Logf(whylog.TraceLevel, "Got messages in channel ID %d with ID >= %d", chanID, mesgID)

	defer msgs.Close()
	for msgs.Next() {
		var msg sake_messages.Message
		var contentsB64 string

		err := msgs.Scan(&msg.MesgID, &msg.UserID, &msg.ChanID, &contentsB64, &msg.MesgType, &msg.RefID)
		if err != nil {
      logging.Chan.Logf(whylog.WarnLevel, "Failed to process message with ID %d: %v", msg.MesgID, err)
			continue
		}
		msg.Content = string(sake_core.Bytes([]byte(contentsB64)))
		msg.Timestamp = sake_core.Timestamp(msg.MesgID)
		ret = append(ret, msg)
	}

	if err = msgs.Err(); err != nil {
    logging.Chan.Logf(whylog.WarnLevel, "Failed to fetch all messages with ID >= %d in channel ID %d: %v", mesgID, chanID, err)
		return nil, fmt.Errorf("Failed to fetch all messages after %d for ChanID %d: %v", mesgID, chanID, err)
	}

  logging.Chan.Logf(whylog.TraceLevel, "Successfully fetched %d messages with ID >= %d from channel ID %d", len(ret), mesgID, chanID)
	return ret, nil
}

func GetAllMessages(chanID int64) ([]sake_messages.Message, error) {
	return GetAllMessagesAfter(chanID, 0) // from the beginning of time
}
