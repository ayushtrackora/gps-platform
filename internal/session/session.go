package session

import "time"

type Session struct {
	IMEI string

	ConnectedAt time.Time
	LastSeen    time.Time

	RemoteAddr string
}
