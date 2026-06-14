package listener

import (
	"context"
	"log"
	"net"
)

type TCPListener struct {
	Addr string
}

func NewTCP(addr string) *TCPListener {
	return &TCPListener{
		Addr: addr,
	}
}

func (t *TCPListener) Start(
	ctx context.Context,
	handler func(net.Conn),
) error {

	ln, err := net.Listen("tcp", t.Addr)
	if err != nil {
		return err
	}

	log.Printf("TCP listening on %s", t.Addr)

	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	for {

		conn, err := ln.Accept()
		if err != nil {

			select {
			case <-ctx.Done():
				return nil
			default:
				continue
			}
		}

		go handler(conn)
	}
}
