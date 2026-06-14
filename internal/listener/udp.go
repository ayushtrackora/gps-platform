package listener

import (
	"context"
	"log"
	"net"
)

type UDPListener struct {
	Addr string
}

func NewUDP(addr string) *UDPListener {
	return &UDPListener{
		Addr: addr,
	}
}

func (u *UDPListener) Start(
	ctx context.Context,
	handler func([]byte, *net.UDPAddr),
) error {

	addr, err := net.ResolveUDPAddr("udp", u.Addr)
	if err != nil {
		return err
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}

	log.Printf("UDP listening on %s", u.Addr)

	go func() {
		<-ctx.Done()
		_ = conn.Close()
	}()

	buf := make([]byte, 4096)

	for {

		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {

			select {
			case <-ctx.Done():
				return nil
			default:
				continue
			}
		}

		packet := make([]byte, n)
		copy(packet, buf[:n])

		go handler(packet, remote)
	}
}
