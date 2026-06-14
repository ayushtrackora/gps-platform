package gt06

var crcTable = [256]uint16{
	0x0000, 0x1189, 0x2312, 0x329B, 0x4624, 0x57AD, 0x6536, 0x74BF,
	0x8C48, 0x9DC1, 0xAF5A, 0xBED3, 0xCA6C, 0xDBE5, 0xE97E, 0xF8F7,
	// Remaining values generated at init
}

func init() {
	for i := 16; i < 256; i++ {

		crc := uint16(i)

		for j := 0; j < 8; j++ {

			if crc&1 != 0 {
				crc = (crc >> 1) ^ 0x8408
			} else {
				crc >>= 1
			}
		}

		crcTable[i] = crc
	}
}

func CRCITU(data []byte) uint16 {

	crc := uint16(0xFFFF)

	for _, b := range data {

		idx := byte(crc) ^ b

		crc = (crc >> 8) ^ crcTable[idx]
	}

	return ^crc
}

func ValidateCRC(
	data []byte,
	expected uint16,
) bool {

	actual := CRCITU(data)

	return actual == expected
}
