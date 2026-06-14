package gt06

import "fmt"

type StatusPacket struct {
	Raw []byte
}

func ParseStatus(
	pkt *Packet,
) (*StatusPacket, error) {

	if pkt.Protocol != 0x13 {

		return nil,
			fmt.Errorf(
				"not status packet",
			)
	}

	return &StatusPacket{
		Raw: pkt.Payload,
	}, nil
}
