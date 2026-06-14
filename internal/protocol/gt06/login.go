package gt06

import (
	"encoding/hex"
	"fmt"
)

type LoginPacket struct {
	IMEI string
}

func ParseLogin(
	pkt *Packet,
) (*LoginPacket, error) {

	if pkt.Protocol != 0x01 {
		return nil, fmt.Errorf(
			"not login packet",
		)
	}

	if len(pkt.Payload) != 8 {
		return nil, fmt.Errorf(
			"invalid login payload length: %d",
			len(pkt.Payload),
		)
	}

	imei := decodeBCD(
		pkt.Payload,
	)

	return &LoginPacket{
		IMEI: imei,
	}, nil
}

func decodeBCD(
	data []byte,
) string {

	raw := hex.EncodeToString(data)

	if len(raw) > 15 {
		raw = raw[1:]
	}

	return raw
}
