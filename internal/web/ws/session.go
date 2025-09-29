package sake_ws

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/websocket"
	sake_channels "github.com/axllr8tr/sake-backend/internal/core/channels"
	sake_user "github.com/axllr8tr/sake-backend/internal/core/user"
  sake_core "github.com/axllr8tr/sake-backend/internal/core/common"

	events "github.com/axllr8tr/sake-backend/internal/types/rtevents"
)

type WebSocketEvent struct {
	Type    events.RtEvent `json:"event_type"`
	Payload any            `json:"payload,omitempty"`
}

type LoginPayload struct {
	UserID string `json:"user_id"`
	ChanID string `json:"chan_id"`
	Token  string `json:"token"`
}

type wrappedEvent struct {
	IsFromServer bool
	RTPeer       *RealtimePeer
	ChanID       int64
	Event        WebSocketEvent
}

type RealtimePeer struct {
	Basic    *sake_channels.Peer
	Conn     *websocket.Conn
	Incoming *chan wrappedEvent
	Outgoing *chan wrappedEvent
  OutDone  *chan struct{}
  PeerGone bool
}

type RealtimeChannel struct {
	Basic    *sake_channels.Channel
	Peers    map[int64]RealtimePeer
	Outgoing *chan WebSocketEvent
}

type RealtimeHub struct {
	Channels       map[int64]RealtimeChannel
}

var GlobalRTHub *RealtimeHub

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func Initialize() {
	GlobalRTHub = &RealtimeHub{
		Channels: make(map[int64]RealtimeChannel),
	}
	go handleEvents()
}

func HandleWebSocketConnection(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade websocket: %v", err)
		return
	}

	defer conn.Close()

	// INITIAL LOGON //
	_, messageBytes, err := conn.ReadMessage()
	if err != nil {
		log.Printf("Failed to read initial message: %v", err)
		return
	}

	login := LoginPayload{}

	err = json.Unmarshal(messageBytes, &login)
	if err != nil {
		log.Printf("Failed to unmarshal initial message: %v", err)
		return
	}

	userID, err := strconv.ParseInt(login.UserID, 10, 64)
	if err != nil {
		log.Printf("Initial message: UserID: %v", err)
		return
	}

	valid := sake_user.ValidateToken(userID, []byte(login.Token))
	if !valid {
		log.Printf("Connection not authorized")
		return
	}

	chanID, err := strconv.ParseInt(login.ChanID, 10, 64)
	if err != nil {
		log.Printf("Initial message: ChanID: %v", err)
		return
	}

	basicPeer, err := sake_channels.GetPeer(chanID, userID)
	if err != nil {
		log.Printf("Failed to get peer info: %v", err)
		return
	}

  notifMode := basicPeer.ChanID == sake_core.NoID
  rtChan := &RealtimeChannel{}

  if !notifMode {
  	rtChan, err = initOrGetRtChannel(chanID)
	  if err != nil || rtChan == nil {
		  log.Printf("Failed to get or initialize realtime channel: %v", err)
  		return
	  }
  }

	incomingChan := make(chan wrappedEvent)
	outgoingChan := make(chan wrappedEvent)
  done := make(chan struct{})

	rtPeer := RealtimePeer{
		Basic:    basicPeer,
		Conn:     conn,
		Incoming: &incomingChan,
		Outgoing: &outgoingChan,
    OutDone:  &done,
    PeerGone: false,
	}

  if !notifMode {
	  rtChan.Peers[userID] = rtPeer
  }

  if notifMode {
    chans := basicPeer.FetchChannelIDs()
    for _, chanID := range chans {
      rtChan, err := initOrGetRtChannel(chanID)
      if err != nil {
        continue
      }
      rtChan.Peers[userID] = rtPeer
    }
  }


	go sendEventsToPeer(&rtPeer)
	go listenForPeerEvents(rtPeer)
	go playPingPong(&rtPeer, 30, done)

	*rtPeer.Outgoing <- wrappedEvent{
		IsFromServer: true,
		Event: WebSocketEvent{
			Type: events.Ok,
		},
	}

	for {
		// EVENT SENDING //
		_, messageBytes, err := conn.ReadMessage()
		if err != nil {
			log.Printf("Connection closed: %v", err)
      close(*rtPeer.OutDone)
      rtPeer.PeerGone = true
			return
		}
		var msg WebSocketEvent
		err = json.Unmarshal(messageBytes, &msg)
		if err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}
		// wrappedEvent := wrappedEvent{ IsFromServer: false,  RTPeer: rtPeer, Event: msg}
		// *rtPeer.Incoming <- wrappedEvent // nothing here just yet
	}
}

func pushEventToChannel(channel RealtimeChannel, event WebSocketEvent) {
	*channel.Outgoing <- event
}

func handleChannelEvents(channel *RealtimeChannel) {
	for event := range *channel.Outgoing {
		for _, peer := range channel.Peers {
      if peer.PeerGone {
        return
      }
			wrappedEvent := wrappedEvent{IsFromServer: true, RTPeer: &peer, ChanID: channel.Basic.ChanID, Event: event}
			*peer.Outgoing <- wrappedEvent
		}
	}
}

func playPingPong(peer *RealtimePeer, period int, done chan struct{}) {
	if peer.Outgoing == nil {
		return
	}
	peerChan := *peer.Outgoing
  ticker := time.NewTicker(time.Duration(period) * time.Second)
  defer ticker.Stop()
	for {
    select {
      case <- done:
        peer.PeerGone = true
        return
      case <- ticker.C:
    		peerChan <- wrappedEvent {
	    		Event: WebSocketEvent {
		    		Type: events.Ping,
			    },
    		}
    }
	}
}

func sendEventsToPeer(peer *RealtimePeer) {
	for event := range *peer.Outgoing {
		messageBytes, err := json.Marshal(event.Event)
		if err != nil {
			log.Printf("Error marshaling message: %v", err)
			continue
		}
		if err := peer.Conn.WriteMessage(websocket.TextMessage, messageBytes); err != nil {
			log.Printf("Error writing message to client: %v", err)
      close(*peer.OutDone)
			close(*peer.Outgoing)
      peer.PeerGone = true
			return
		}
	}
}

func listenForPeerEvents(peer RealtimePeer) {
	for event := range *peer.Incoming {
		globalEventBus <- event
	}
}

func SendToRTChannel(chanID int64, event WebSocketEvent) error {
  evt := wrappedEvent{
		Event:  event,
		ChanID: chanID,
		RTPeer: nil,
	}
  globalEventBus <- evt
	return nil
}

// WARN: Should also return an error, but oh well. Also, I just have some mixed feelings about this code...
func initOrGetRtChannel(chanID int64) (*RealtimeChannel, error) {
	basicChan, err := sake_channels.FetchChannel(chanID)
	if err != nil {
		return nil, err
	}

	rtChannel, ok := GlobalRTHub.Channels[chanID]
	if !ok {
		eventChan := make(chan WebSocketEvent)
		// initialize this channel for realtime //
		GlobalRTHub.Channels[basicChan.ChanID] = RealtimeChannel{
			Basic:    &basicChan,
			Outgoing: &eventChan,
			Peers:    make(map[int64]RealtimePeer),
		}
		rtChannel, ok = GlobalRTHub.Channels[chanID]
		if !ok {
			return nil, errors.New("Failed to init new realtime channel")
		}
		go handleChannelEvents(&rtChannel)
	}
	return &rtChannel, nil
}

var globalEventBus = make(chan wrappedEvent)

func handleEvents() {
	for event := range globalEventBus {
		switch event.Event.Type {
		case events.NewMessage:
			rtChan, _ := initOrGetRtChannel(event.ChanID)
			if rtChan == nil {
				continue
			}
			*rtChan.Outgoing <- event.Event
			break
		default:
			break
		}
	}
}
