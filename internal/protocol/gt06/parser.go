package gt06

import "fmt"

type ParsedPacket interface{}

func ParsePacket(
	pkt *Packet,
) (ParsedPacket, error) {

	switch pkt.Protocol {

	case 0x01:
		return ParseLogin(pkt)

	case 0x08:
		return ParseHeartbeat(pkt)

	case 0x12:
		return ParseGPS(pkt)

	case 0x13:
		return ParseStatus(pkt)

	case 0x16:
		return ParseAlarm(pkt)

	default:
		return nil, fmt.Errorf(
			"unsupported protocol 0x%02X",
			pkt.Protocol,
		)
	}
}
