package events

type RtEvent string

/*
  So, it would a lot of pain in the neck to implement a full-fledged WebSocket/Realtime API for posting and receiving messages :(
  It would be a good idea to just do RX, as the regular API will just be easier to extend.
*/

// Server-side
const (
	Ok         RtEvent = "ok"
	Error      RtEvent = "error"
	NewMessage RtEvent = "mesg.new"
	Ping       RtEvent = "conn.ping"
)
