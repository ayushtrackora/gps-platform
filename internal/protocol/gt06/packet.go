package gt06

import (
	"encoding/hex"
	"fmt"
)

const (
	StartByteShort1 = 0x78
	StartByteShort2 = 0x78

	StopByte1 = 0x0D
	StopByte2 = 0x0A
)

type Packet struct {
	StartBytes [2]byte
	Length     byte
	Protocol   byte
	Payload    []byte
	Serial     uint16
	CRC        uint16
	Raw        []byte
}

func (p *Packet) Hex() string {
	return hex.EncodeToString(p.Raw)
}

func (p *Packet) String() string {
	return fmt.Sprintf(
		"Protocol=0x%02X Length=%d Serial=%d PayloadLen=%d",
		p.Protocol,
		p.Length,
		p.Serial,
		len(p.Payload),
	)
}

func (p *Packet) IsLogin() bool {
	return p.Protocol == 0x01
}

func (p *Packet) IsHeartbeat() bool {
	return p.Protocol == 0x08
}

func (p *Packet) IsGPS() bool {
	return p.Protocol == 0x12
}

func (p *Packet) IsStatus() bool {
	return p.Protocol == 0x13
}

func (p *Packet) IsAlarm() bool {
	return p.Protocol == 0x16
}
