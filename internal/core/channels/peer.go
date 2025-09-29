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

type Peer struct {
	ChanID int64
	UserID int64
	Perms  int64
}

func (ch Channel) GetPeers() ([]Peer, error) {
	peers := []Peer{}
	rows, err := sake_db.MetaQuery(
		"SELECT "+
			"chan_id, user_id, perms "+
			"FROM "+
			"peers "+
			"WHERE chan_id=$1",
		ch.ChanID,
	)
	if err != nil {
		return nil, nil
	}

	defer rows.Close()

	for rows.Next() {
		var peer Peer
		err := rows.Scan(&peer.ChanID, &peer.UserID, &peer.Perms)
		if err != nil {
			logging.Chan.Logf(whylog.WarnLevel, "Got an error while processing peers for channel: %v", err)
			continue
		}
		peers = append(peers, peer)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Failed to get peers: %w", err)
	}
	return peers, err
}

func (ch Channel) GetPeer(userID int64) (*Peer, error) {
	peer := Peer{}
	err := sake_db.MetaQRow(
		"SELECT "+
			"chan_id, user_id, perms "+
			"FROM "+
			"peers "+
			"WHERE chan_id=$1 AND user_id=$2",
		ch.ChanID, userID,
	).Scan(&peer.ChanID, &peer.UserID, &peer.Perms)
	if err != nil {
		return nil, err
	}
	return &peer, err
}

func GetPeer(chanID int64, userID int64) (*Peer, error) {
	peer := Peer{}
	if chanID == sake_core.NoID {
		// No-channel peer
		peer.ChanID = sake_core.NoID
		peer.UserID = userID
		peer.Perms = perms.OwnerPerms
		return &peer, nil
	}
	err := sake_db.MetaQRow(
		"SELECT "+
			"chan_id, user_id, perms "+
			"FROM "+
			"peers "+
			"WHERE chan_id=$1 AND user_id=$2",
		chanID, userID,
	).Scan(&peer.ChanID, &peer.UserID, &peer.Perms)
	if err != nil {
		return &Peer{}, err
	}
	return &peer, err
}

func (ch Channel) AddPeer(userID int64) error {
	_, err := sake_db.MetaExec(
		"INSERT INTO "+
			"peers  (chan_id, user_id, perms) "+
			"VALUES ($1,      $2,      $3)",
		ch.ChanID, userID, ch.DefaultPerms,
	)
	return err
}

func (ch Channel) AddPeerWithPerms(userID int64, perms int64) error {
	_, err := sake_db.MetaExec(
		"INSERT INTO "+
			"peers  (chan_id, user_id, perms) "+
			"VALUES ($1,      $2,      $3)",
		ch.ChanID, userID, perms,
	)
	return err
}

// Peer interface //
func (p *Peer) Join(chanID int64) error {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to join channel ID %d as user ID %d", chanID, p.UserID)
	channel, err := FetchChannel(chanID)
	if err != nil || !channel.Public {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to join channel ID %d as user ID %d: %v (or the channel is not public)", chanID, p.UserID, err)
		return errors.New("Cannot join channel")
	}
	err = channel.AddPeer(p.UserID)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to join channel ID %d as user ID %d: %v", chanID, p.UserID, err)
		return err
	}
	p.ChanID = channel.ChanID
	p.Perms = channel.DefaultPerms

  logging.Chan.Logf(whylog.TraceLevel, "Successfully joined channel ID %d as user ID %d", chanID, p.UserID)
	return nil
}

func (p Peer) Post(message sake_messages.Message) (int64, error) {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to post to channel ID %d as user ID %d", p.ChanID, p.UserID)
	if perms.Normalize(p.Perms)&perms.SendMessages == 0 {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to post to channel ID %d as user ID %d: no permissions", p.ChanID, p.UserID)
		return sake_core.NoID, errors.New("No permissions")
	}
	message.ChanID = p.ChanID
	message.UserID = p.UserID
	mesgID, err := sake_messages.PostStruct(message)
  if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to post to channel ID %d as user ID %d: %v", p.ChanID, p.UserID, err)
  }

  logging.Chan.Logf(whylog.TraceLevel, "Successfully posted to channel ID %d as user ID %d", p.ChanID, p.UserID)
	return mesgID, nil
}

func (p Peer) Fetch(mesgID int64) (sake_messages.Message, error) {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to fetch message ID %d from channel ID %d as user ID %d", mesgID, p.ChanID, p.UserID)
	if perms.Normalize(p.Perms)&(perms.ReadMessages|perms.ViewChannel) == 0 {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch message ID %d from channel ID %d as user ID %d: no permissions", mesgID, p.ChanID, p.UserID)
		return sake_messages.Message{MesgID: sake_core.NoID}, errors.New("No permissions")
	}
	message, err := sake_messages.FetchMessage(mesgID)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch message ID %d from channel ID %d as user ID %d: %v", mesgID, p.ChanID, p.UserID, err)
		return sake_messages.Message{MesgID: sake_core.NoID}, err
	}
	if message.ChanID != p.ChanID {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch message ID %d from channel ID %d as user ID %d: message exists, but it's in a different channel (got ChanID %d)", mesgID, p.ChanID, p.UserID, message.ChanID)
		return sake_messages.Message{MesgID: sake_core.NoID}, errors.New("Wrong channel")
	}

  logging.Chan.Logf(whylog.TraceLevel, "Successfully fetched message ID %d from channel ID %d as user ID %d", mesgID, p.ChanID, p.UserID)
	return *message, nil
}

func (p Peer) Delete(mesgID int64) error {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to delete message ID %d from channel ID %d as user ID %d", mesgID, p.ChanID, p.UserID)
	message, err := p.Fetch(mesgID)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to delete message ID %d from channel ID %d as user ID %d: %v", mesgID, p.ChanID, p.UserID, err)
		return err
	}
	if message.UserID != p.UserID && perms.Normalize(p.Perms)&perms.DeleteMessages == 0 {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to delete message ID %d from channel ID %d as user ID %d: no permissions", mesgID, p.ChanID, p.UserID)
		return errors.New("No permissions")
	}
	err = sake_messages.DeleteMessage(mesgID)
  if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to delete message ID %d from channel ID %d as user ID %d: %v", mesgID, p.ChanID, p.UserID, err)
    return err
  }
  logging.Chan.Logf(whylog.TraceLevel, "Successfully deleted message ID %d from channel ID %d as user ID %d", mesgID, p.ChanID, p.UserID)
	return nil
}

func (p Peer) FetchAll() ([]sake_messages.Message, error) {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to fetch all messages from channel ID %d as user ID %d", p.ChanID, p.UserID)
	if perms.Normalize(p.Perms)&perms.ReadMessages == 0 {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch all messages from channel ID %d as user ID %d: no permissions", p.ChanID, p.UserID)
		return nil, errors.New("No permissions")
	}
	messages, err := GetAllMessages(p.ChanID)
  if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch all messages from channel ID %d as user ID %d: %v", p.ChanID, p.UserID, err)
    return nil, err
  }
  logging.Chan.Logf(whylog.TraceLevel, "Successfully fetched all %d messages from channel ID %d as user ID %d", len(messages), p.ChanID, p.UserID)
	return messages, nil
}

func (p Peer) FetchChannel() (*Channel, error) {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to fetch channel ID %d as user ID %d", p.ChanID, p.UserID)
	if perms.Normalize(p.Perms)&perms.ViewChannel == 0 {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch channel ID %d as user ID %d: no permissions", p.ChanID, p.UserID)
		return nil, errors.New("No permissions")
	}
	channel, err := FetchChannel(p.ChanID)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch channel ID %d as user ID %d: %v", p.ChanID, p.UserID, err)
		return nil, errors.New("Failed to get channel")
	}
  logging.Chan.Logf(whylog.TraceLevel, "Sucessfully fetched channel ID %d as user ID %d", p.ChanID, p.UserID)
	return &channel, nil
}

func (p Peer) FetchChannelIDs() []int64 {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to fetch channel IDs for user ID %d", p.UserID)
	channels := []int64{}
	rows, err := sake_db.MetaQuery(
		"SELECT "+
			"chan_id "+
			"FROM "+
			"peers "+
			"WHERE user_id=$1",
		p.UserID,
	)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch channel IDs for user ID %d: %v", p.UserID, err)
		return nil
	}

	defer rows.Close()

	for rows.Next() {
		var chanID int64
		err := rows.Scan(&chanID)
		if err != nil {	  	
      logging.Chan.Logf(whylog.TraceLevel, "Warning: got an error while processing channels for user ID %d: %v", p.UserID, err)
			continue
		}
		channels = append(channels, chanID)
	}
	if err := rows.Err(); err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch channel IDs for user ID %d: %v", p.UserID, err)
		return nil
	}
  logging.Chan.Logf(whylog.TraceLevel, "Successfully fetched channel IDs for user ID %d", p.UserID)
	return channels
}

func (p Peer) GetPeers() ([]Peer, error) {
  logging.Chan.Logf(whylog.TraceLevel, "Trying to fetch peers for channel ID %d as user ID %d", p.ChanID, p.UserID)
	if perms.Normalize(p.Perms)&perms.ViewChannel == 0 {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch peers for channel ID %d as user ID %d: no permissions", p.ChanID, p.UserID)
		return nil, errors.New("No permissions")
	}
	channel, err := FetchChannel(p.ChanID)
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch own channel (ID %d) as user ID %d: %v", p.ChanID, p.UserID, err)
		return nil, errors.New("Failed to get peer's channel")
	}
	peers, err := channel.GetPeers()
	if err != nil {
    logging.Chan.Logf(whylog.TraceLevel, "Failed to fetch peers for channel ID %d as user ID %d: %v", p.ChanID, p.UserID, err)
		return nil, errors.New("Failed to get channel peers")
	}
  logging.Chan.Logf(whylog.TraceLevel, "Successfully fetched %d peers for channel ID %d as user ID %d", len(peers), p.ChanID, p.UserID)
	return peers, nil
}
