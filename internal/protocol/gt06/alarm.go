package gt06

import "fmt"

type AlarmPacket struct {
	Raw []byte
}

func ParseAlarm(
	pkt *Packet,
) (*AlarmPacket, error) {

	if pkt.Protocol != 0x16 {

		return nil,
			fmt.Errorf(
				"not alarm packet",
			)
	}

	return &AlarmPacket{
		Raw: pkt.Payload,
	}, nil
}
