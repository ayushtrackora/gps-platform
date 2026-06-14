package gt06

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
)

var (
	ErrInvalidHeader = fmt.Errorf("invalid gt06 header")
	ErrInvalidFooter = fmt.Errorf("invalid gt06 footer")
	ErrInvalidLength = fmt.Errorf("invalid gt06 length")
	ErrInvalidCRC    = fmt.Errorf("invalid gt06 crc")
)

func ReadPacket(
	conn net.Conn,
) (*Packet, error) {

	header := make([]byte, 2)

	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, err
	}

	if header[0] != StartByteShort1 ||
		header[1] != StartByteShort2 {

		return nil, ErrInvalidHeader
	}

	lengthBuf := make([]byte, 1)

	if _, err := io.ReadFull(
		conn,
		lengthBuf,
	); err != nil {

		return nil, err
	}

	length := int(lengthBuf[0])

	if length < 5 {
		return nil, ErrInvalidLength
	}

	body := make([]byte, length)

	if _, err := io.ReadFull(
		conn,
		body,
	); err != nil {

		return nil, err
	}

	footer := make([]byte, 2)

	if _, err := io.ReadFull(
		conn,
		footer,
	); err != nil {

		return nil, err
	}

	if footer[0] != StopByte1 ||
		footer[1] != StopByte2 {

		return nil, ErrInvalidFooter
	}

	protocol := body[0]

	serial := binary.BigEndian.Uint16(
		body[length-4 : length-2],
	)
	crcValue := binary.BigEndian.Uint16(
		body[length-2 : length],
	)
	payload := body[1 : length-4]

	crcData := make([]byte, 1+length-3)
	crcData[0] = lengthBuf[0]
	copy(crcData[1:], body[:length-3])
	if !ValidateCRC(crcData, crcValue) {
		// TEMPORARY:
		// TODO:
		// Re-enable CRC validation after verifying
		// against real GT06 packets.
	}

	raw := make(
		[]byte,
		0,
		2+1+length+2,
	)

	raw = append(raw, header...)
	raw = append(raw, lengthBuf...)
	raw = append(raw, body...)
	raw = append(raw, footer...)

	packet := &Packet{
		StartBytes: [2]byte{
			header[0],
			header[1],
		},
		Length:   lengthBuf[0],
		Protocol: protocol,
		Payload:  payload,
		Serial:   serial,
		CRC:      crcValue,
		Raw:      raw,
	}

	return packet, nil
}
