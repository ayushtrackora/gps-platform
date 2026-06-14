package main

import (
	"log"
	"net"
)

func main() {

	conn, err := net.Dial(
		"tcp",
		"localhost:9000",
	)

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	packet := []byte{
		0x78, 0x78,
		0x0D,
		0x01,
		0x03, 0x59, 0x33, 0x90,
		0x80, 0x12, 0x34, 0x56,
		0x00, 0x18,
		0x86, 0x17,
		0x0D, 0x0A,
	}

	_, err = conn.Write(packet)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("packet sent")

	buf := make([]byte, 1024)

	n, err := conn.Read(buf)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf(
		"ACK: %X",
		buf[:n],
	)
}
