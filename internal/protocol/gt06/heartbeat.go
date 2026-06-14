package gt06

import "fmt"

type HeartbeatPacket struct {
	Raw []byte
}

func ParseHeartbeat(
	pkt *Packet,
) (*HeartbeatPacket, error) {

	if pkt.Protocol != 0x08 {
		return nil, fmt.Errorf(
			"not heartbeat packet",
		)
	}

	return &HeartbeatPacket{
		Raw: pkt.Payload,
	}, nil
}
