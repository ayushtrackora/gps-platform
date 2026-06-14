package gt06

import "errors"

var (
	ErrInvalidFrame = errors.New("invalid frame")
	ErrCRCMismatch  = errors.New("crc mismatch")
	ErrUnknownProto = errors.New("unknown protocol")
)
