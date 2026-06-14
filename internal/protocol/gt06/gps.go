package gt06

import "fmt"

type GPSPacket struct {
	Raw []byte
}

func ParseGPS(
	pkt *Packet,
) (*GPSPacket, error) {

	if pkt.Protocol != 0x12 {

		return nil,
			fmt.Errorf(
				"not gps packet",
			)
	}

	return &GPSPacket{
		Raw: pkt.Payload,
	}, nil
}
