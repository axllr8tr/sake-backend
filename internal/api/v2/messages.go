package sake_api_v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/bwmarrin/snowflake"
	"github.com/axllr8tr/sake-backend/internal/api/common"
	"github.com/axllr8tr/sake-backend/internal/core/channels"
	"github.com/axllr8tr/sake-backend/internal/core/messages"
	"github.com/axllr8tr/sake-backend/internal/types/rtevents"
	"github.com/axllr8tr/sake-backend/internal/web/middleware"
	"github.com/axllr8tr/sake-backend/internal/web/ws"
)

type formattedMessage struct {
	UserID    string `json:"user_id"`
	ChanID    string `json:"chan_id"`
	MesgID    string `json:"mesg_id"`
	Content   string `json:"content"`
	MesgType  int16  `json:"mesg_type"`
	RefID     string `json:"ref_id"`
	Timestamp string `json:"timestamp"`
}

func initMessages() {
	// Requiring auth
	sake_api.HandleAuth("GET /api/v2/messages/channel/{chanid}", channelMessages)
	sake_api.HandleAuth("POST /api/v2/messages/channel/{chanid}", postMessage)

	sake_api.HandleAuth("GET /api/v2/messages/channel/{chanid}/{mesgid}", messageByID)
	//  sake_api.HandleAuth("PUT /api/v2/messages/channel/{chanid}/{mesgid}", editMessage)
	//  sake_api.HandleAuth("DELETE /api/v2/messages/channel/{chanid}/{mesgid}", deleteMessage)

}

func channelMessages(w http.ResponseWriter, r *http.Request) {
	response := struct {
		Messages []formattedMessage `json:"messages"`
	}{}
	chanIdUnparsed := r.PathValue("chanid")
	chanID, err := strconv.ParseInt(chanIdUnparsed, 10, 64)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}
	userID := r.Context().Value(sake_middleware.AuthUserID)
	peer, err := sake_channels.GetPeer(chanID, userID.(int64))
	if err != nil {
		sake_api.WriteTextResponse(w, 404, "No such channel or you do not have permissions\r\n")
		return
	}

	messagesFormatted := []formattedMessage{}
	messagesRaw, err := peer.FetchAll()
	if err != nil {
		sake_api.WriteTextResponse(w, 404, fmt.Sprintf("Failed to fetch messages: %v\r\n", err))
		return
	}

	for _, message := range messagesRaw {
		messageDest := formattedMessage{}
		messageDest.UserID = strconv.FormatInt(message.UserID, 10)
		messageDest.ChanID = strconv.FormatInt(message.ChanID, 10)
		messageDest.MesgID = strconv.FormatInt(message.MesgID, 10)
		messageDest.Content = message.Content
		messageDest.MesgType = message.MesgType
		messageDest.RefID = strconv.FormatInt(message.RefID, 10)
		messageDest.Timestamp = strconv.FormatInt(message.Timestamp, 10)
		messagesFormatted = append(messagesFormatted, messageDest)
	}
	response.Messages = messagesFormatted
	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		sake_api.WriteTextResponse(w, 500, "Internal error\r\n")
		return
	}

	return
}

func postMessage(w http.ResponseWriter, r *http.Request) {
	messageRequest := struct {
		Content  string `json:"content"`
		MesgType int16  `json:"mesg_type"`
		RefID    string `json:"ref_id"`
	}{}
	messageResponse := struct {
		MesgID string `json:"mesg_id"`
	}{}

	userID := r.Context().Value(sake_middleware.AuthUserID)

	chanIdUnparsed := r.PathValue("chanid")
	chanID, err := strconv.ParseInt(chanIdUnparsed, 10, 64)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	peer, err := sake_channels.GetPeer(chanID, userID.(int64))
	if err != nil {
		sake_api.WriteTextResponse(w, 404, "No such channel or you do not have permissions\r\n")
		return
	}

	err = json.NewDecoder(r.Body).Decode(&messageRequest)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	refID, err := strconv.ParseInt(messageRequest.RefID, 10, 64)
	if err != nil {
		refID = -1
	}

	mesgID, err := peer.Post(sake_messages.Message{
		MesgType: messageRequest.MesgType,
		Content:  messageRequest.Content,
		RefID:    refID,
	})
	if err != nil {
		sake_api.WriteTextResponse(w, 404, fmt.Sprintf("Failed to post message: %v", err))
		return
	}

	mesgIdFormatted := strconv.FormatInt(mesgID, 10)

	go sake_ws.SendToRTChannel(chanID, sake_ws.WebSocketEvent{
		Type: events.NewMessage,
		Payload: formattedMessage{
			UserID:    strconv.FormatInt(userID.(int64), 10),
			ChanID:    chanIdUnparsed,
			MesgID:    mesgIdFormatted,
			Timestamp: strconv.FormatInt(snowflake.ParseInt64(mesgID).Time(), 10),
			RefID:     strconv.FormatInt(refID, 10),
			MesgType:  messageRequest.MesgType,
			Content:   messageRequest.Content,
		},
	})

	messageResponse.MesgID = mesgIdFormatted

	err = json.NewEncoder(w).Encode(messageResponse)
	if err != nil {
		sake_api.WriteTextResponse(w, 500, "Internal error\r\n")
		return
	}
	return
}

func messageByID(w http.ResponseWriter, r *http.Request) {
	chanIdUnparsed := r.PathValue("chanid")
	chanID, err := strconv.ParseInt(chanIdUnparsed, 10, 64)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	mesgIdUnparsed := r.PathValue("mesgid")
	mesgID, err := strconv.ParseInt(mesgIdUnparsed, 10, 64)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	userID := r.Context().Value(sake_middleware.AuthUserID)

	peer, err := sake_channels.GetPeer(chanID, userID.(int64))

	message, err := peer.Fetch(mesgID)
	if err != nil {
		sake_api.WriteTextResponse(w, 404, fmt.Sprintf("Failed to fetch message: %v", err))
		return
	}

	messageFormatted := formattedMessage{
		UserID:    strconv.FormatInt(message.UserID, 10),
		MesgID:    strconv.FormatInt(message.MesgID, 10),
		ChanID:    strconv.FormatInt(message.ChanID, 10),
		RefID:     strconv.FormatInt(message.RefID, 10),
		Content:   message.Content,
		MesgType:  message.MesgType,
		Timestamp: strconv.FormatInt(message.Timestamp, 10),
	}

	err = json.NewEncoder(w).Encode(messageFormatted)
	if err != nil {
		sake_api.WriteTextResponse(w, 500, "Internal error\r\n")
		return
	}
	return
}
