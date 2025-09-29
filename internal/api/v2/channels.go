package sake_api_v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/axllr8tr/sake-backend/internal/api/common"
	"github.com/axllr8tr/sake-backend/internal/core/channels"
	sake_core "github.com/axllr8tr/sake-backend/internal/core/common"
	sake_perms "github.com/axllr8tr/sake-backend/internal/types/perms"
	"github.com/axllr8tr/sake-backend/internal/web/middleware"
)

func initChannels() {
	sake_api.HandleAuth("GET /api/v2/channels/{chanid}", channelByID)
	sake_api.HandleAuth("GET /api/v2/channels", getChannels)    // channels available to peer
	sake_api.HandleAuth("POST /api/v2/channels", createChannel) // standalone channel
	sake_api.HandleAuth("POST /api/v2/channels/{chanid}/join", joinChannel)
}

func channelByID(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(sake_middleware.AuthUserID)
	channelResponse := struct {
		DispName string `json:"display_name"`
		Desc     string `json:"description"`
		ChanID   string `json:"chan_id"`
		OwnerID  string `json:"owner_id"`
		Public   bool   `json:"is_public"`
		ChanType int    `json:"chan_type"`
		Avatar   string `json:"avatar"`
	}{}
	chanIdUnparsed := r.PathValue("chanid")
	chanID, err := strconv.ParseInt(chanIdUnparsed, 10, 64)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	peer, err := sake_channels.GetPeer(chanID, userID.(int64))
	if err != nil {
		sake_api.WriteTextResponse(w, 404, fmt.Sprintf("Failed to fetch peer: %v\r\n", err))
		return
	}

	channel, err := peer.FetchChannel()
	if err != nil {
		sake_api.WriteTextResponse(w, 404, fmt.Sprintf("Failed to fetch channel: %v\r\n", err))
		return
	}

	channelMeta := channel.Metadata

	channelResponse.ChanID = strconv.FormatInt(channel.ChanID, 10)
	channelResponse.OwnerID = strconv.FormatInt(channel.OwnerID, 10)
	channelResponse.Public = channel.Public
	channelResponse.ChanType = int(channel.ChanType)
	channelResponse.DispName = channelMeta.Name
	channelResponse.Desc = channelMeta.Desc
	channelResponse.Avatar = strconv.FormatInt(channelMeta.Avatar, 10)

	err = json.NewEncoder(w).Encode(channelResponse)
	if err != nil {
		w.WriteHeader(500)
		sake_api.WriteTextResponse(w, 404, "Internal error\r\n")
		return
	}
	return
}

func getChannels(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(sake_middleware.AuthUserID).(int64)
	response := struct {
		Channels []string `json:"channels"`
	}{}
	peer, _ := sake_channels.GetPeer(sake_core.NoID, userID)
	channelIds := peer.FetchChannelIDs()

	for _, channelId := range channelIds {
		response.Channels = append(response.Channels, strconv.FormatInt(channelId, 10))
	}

	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		sake_api.WriteTextResponse(w, 500, "Internal error\r\n")
		return
	}
	return
}

func createChannel(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(sake_middleware.AuthUserID).(int64)
	channelRequest := struct {
		DispName string `json:"display_name"`
		Desc     string `json:"description"`
		ChanType int    `json:"chan_type"`
		Public   bool   `json:"is_public"`
		Perms    string `json:"perms"`
	}{}
	channelResponse := struct {
		ChanID string `json:"chan_id"`
	}{}

	err := json.NewDecoder(r.Body).Decode(&channelRequest)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	permsUnparsed := channelRequest.Perms
	perms, err := strconv.ParseInt(permsUnparsed, 10, 64)
	if err != nil {
		perms = sake_channels.GlobalDefaultPerms
	}

	chanID, err := sake_channels.CreateChannel(userID, channelRequest.Public, sake_channels.ChannelType(channelRequest.ChanType), perms)
	if err != nil {
		sake_api.WriteTextResponse(w, 403, fmt.Sprintf("Error when creating channel: %v\r\n", err))
		return
	}
	err = sake_channels.SetMetadata(chanID, channelRequest.DispName, channelRequest.Desc)
	if err != nil {
		sake_api.WriteTextResponse(w, 403, fmt.Sprintf("Error when creating channel: %v\r\n", err))
		return
	}

	channel, _ := sake_channels.FetchChannel(chanID)
	channel.AddPeerWithPerms(userID, sake_perms.Administrator)

	channelResponse.ChanID = strconv.FormatInt(chanID, 10)

	err = json.NewEncoder(w).Encode(channelResponse)
	if err != nil {
		sake_api.WriteTextResponse(w, 500, "Internal error\r\n")
		return
	}
	return
}

func joinChannel(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(sake_middleware.AuthUserID).(int64)
	chanIdUnparsed := r.PathValue("chanid")
	chanID, err := strconv.ParseInt(chanIdUnparsed, 10, 64)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}
	peer, err := sake_channels.GetPeer(chanID, userID)
	if err == nil {
		sake_api.WriteTextResponse(w, 304, "User already in channel\r\n")
		return
	}
	peer.UserID = userID
	err = peer.Join(chanID)
	if err != nil {
		return
	}

	sake_api.WriteTextResponse(w, 204, "")
	return
}
