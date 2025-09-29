package sake_messages

import (
	"errors"

  "github.com/axllr8tr/whylog"

	"github.com/axllr8tr/sake-backend/internal/core/common"
  "github.com/axllr8tr/sake-backend/internal/logging"
	"github.com/axllr8tr/sake-backend/internal/db"
)

type Message struct {
	MesgID    int64
	UserID    int64
	ChanID    int64
	RefID     int64
	MesgType  int16
	Content   string
	Timestamp int64 // out-of-db
}

func Post(userID int64, chanID int64, refID int64, mesgType int16, content string) (int64, error) {
  logging.Logf(whylog.TraceLevel, "Trying to post a message into channel ID %d as user ID %d", chanID, userID)
	mesgID := sake_core.Snowflake()

	contentBase64 := sake_core.Base64([]byte(content))
	if len(content) >= 16384 {
    logging.Logf(whylog.TraceLevel, "Failed to post into channel ID %d as user ID %d: contents too big", chanID, userID)
		return 0, errors.New("Messsge content too big")
	}

	res, err := sake_db.MetaExec(
		"INSERT INTO "+
			"messages "+
			"(mesg_id, user_id, chan_id, mesg_content,  mesg_type, ref)"+
			"VALUES "+
			"($1,      $2,      $3,      $4,            $5,        $6)",
		mesgID, userID, chanID, contentBase64, mesgType, refID,
	)
	if err != nil || res.RowsAffected() != 1 {
    logging.Logf(whylog.WarnLevel, "Failed to post into channel ID %d as user ID %d: %v", chanID, userID, err)
		return 0, err
	}

  logging.Logf(whylog.TraceLevel, "Message posted successfully and assigned message ID %d", mesgID)
	return mesgID, nil
}

func PostStruct(msg Message) (int64, error) {
	userID := msg.UserID
	chanID := msg.ChanID
	mesgType := msg.MesgType
	refID := msg.RefID
	content := msg.Content

	mesgID, err := Post(userID, chanID, refID, mesgType, content)
	return mesgID, err
}

func FetchMessage(msgid int64) (*Message, error) {
  logging.Logf(whylog.TraceLevel, "Trying to fetch message with ID %d", msgid)
	var ret Message

	msg_b64 := ""
	err := sake_db.MetaQRow(
		"SELECT mesg_id, user_id, chan_id, mesg_content, mesg_type, ref FROM messages WHERE mesg_id=$1", msgid,
	).Scan(&ret.MesgID, &ret.UserID, &ret.ChanID, &msg_b64, &ret.MesgType, &ret.RefID)

	if err != nil {
    logging.Logf(whylog.TraceLevel, "Failed to fetch message with ID %d: %v", msgid, err)
		return nil, err
	}

	// NOTE: As sake_core.Bytes([]byte) only returns type []byte, its behavior with faulty base64-encoded contents is unknown to me.
	// At the very least because I forgot what I put in there ¯\_(ツ)_/¯
	msgIntermediate := sake_core.Bytes([]byte(msg_b64))
	ret.Content = string(msgIntermediate)

	ret.Timestamp = sake_core.Timestamp(ret.MesgID)

  logging.Logf(whylog.TraceLevel, "Message with ID %d fetched successfully", msgid) // oh no...
	return &ret, nil
}

func DeleteMessage(msgid int64) error {
  logging.Logf(whylog.TraceLevel, "Trying to delete message with ID %d", msgid)
	res, err := sake_db.MetaExec(
		"DELETE FROM messages"+
			"WHERE "+
			"mesg_id=$1",
		msgid,
	)
	if err != nil || res.RowsAffected() != 1 {
    logging.Logf(whylog.WarnLevel, "Failed to delete message with ID %d: %v", msgid, err)
		return errors.New("Failed to delete message")
	}

  logging.Logf(whylog.TraceLevel, "Message with ID %d deleted successfully", msgid)
	return nil
}

func UpdateMessage(msgid int64, newMessage Message) error {
  logging.Logf(whylog.TraceLevel, "Trying to update message with ID %d", msgid)
	res, err := sake_db.MetaExec(
		"UPDATE messages "+
			"SET mesg_content=$2, mesg_type=$3, ref=$4"+
			"WHERE "+
			"mesg_id=$1",
		msgid,
		sake_core.Base64([]byte(newMessage.Content)), newMessage.MesgType, newMessage.RefID,
	)
	if err != nil || res.RowsAffected() != 1 {
    logging.Logf(whylog.WarnLevel, "Failed to update message with ID %d: %v", msgid, err)
		return errors.New("Failed to update message")
	}
    logging.Logf(whylog.TraceLevel, "Message with ID %d updated successfully", msgid)
	return nil
}
