package sake_api_v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/axllr8tr/sake-backend/internal/api/common"
	"github.com/axllr8tr/sake-backend/internal/core/channels"
	"github.com/axllr8tr/sake-backend/internal/web/middleware"
)

type PeerFormatted struct {
	ChanID string `json:"chan_id"`
	UserID string `json:"user_id"`
	Perms  string `json:"perms"`
}

func initPeers() {
	sake_api.HandleAuth("GET /api/v2/peers/channel/{chanid}", peersByChanID)
}

func peersByChanID(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(sake_middleware.AuthUserID)
	peerResponse := struct {
		Peers []PeerFormatted `json:"peers"`
	}{}
	chanIdUnparsed := r.PathValue("chanid")
	chanID, err := strconv.ParseInt(chanIdUnparsed, 10, 64)
	if err != nil {
		sake_api.WriteTextResponse(w, 400, "Bad request\r\n")
		return
	}

	peer, err := sake_channels.GetPeer(chanID, userID.(int64))
	if err != nil {
		sake_api.WriteTextResponse(w, 404, fmt.Sprintf("Failed to fetch own peer: %v\r\n", err))
		return
	}

	peers, err := peer.GetPeers()
	if err != nil {
		sake_api.WriteTextResponse(w, 404, fmt.Sprintf("Failed to fetch channel peers: %v\r\n", err))
		return
	}

	var formattedPeers []PeerFormatted
	for _, peer := range peers {
		var peerFormatted PeerFormatted
		peerFormatted.ChanID = strconv.FormatInt(peer.ChanID, 10)
		peerFormatted.UserID = strconv.FormatInt(peer.UserID, 10)
		peerFormatted.Perms = strconv.FormatInt(peer.Perms, 10)
		formattedPeers = append(formattedPeers, peerFormatted)
	}

	peerResponse.Peers = formattedPeers

	err = json.NewEncoder(w).Encode(peerResponse)
	if err != nil {
		w.WriteHeader(500)
		sake_api.WriteTextResponse(w, 404, "Internal error\r\n")
		return
	}
	return
}
