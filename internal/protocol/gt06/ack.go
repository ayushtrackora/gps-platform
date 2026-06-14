package gt06

import (
	"encoding/binary"
)

func BuildACK(
	protocol byte,
	serial uint16,
) []byte {

	length := byte(0x05)

	body := make(
		[]byte,
		0,
		5,
	)

	body = append(
		body,
		protocol,
	)

	serialBytes := make(
		[]byte,
		2,
	)

	binary.BigEndian.PutUint16(
		serialBytes,
		serial,
	)

	body = append(
		body,
		serialBytes...,
	)

	crcInput := append(
		[]byte{length},
		body...,
	)

	crc := CRCITU(
		crcInput,
	)

	crcBytes := make(
		[]byte,
		2,
	)

	binary.BigEndian.PutUint16(
		crcBytes,
		crc,
	)

	packet := make(
		[]byte,
		0,
		10,
	)

	packet = append(
		packet,
		0x78,
		0x78,
	)

	packet = append(
		packet,
		length,
	)

	packet = append(
		packet,
		body...,
	)

	packet = append(
		packet,
		crcBytes...,
	)

	packet = append(
		packet,
		0x0D,
		0x0A,
	)

	return packet
}

func BuildLoginACK(
	serial uint16,
) []byte {

	return BuildACK(
		0x01,
		serial,
	)
}

func BuildHeartbeatACK(
	serial uint16,
) []byte {

	return BuildACK(
		0x08,
		serial,
	)
}
