package server

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"sync"

	"github.com/your-org/gps-platform/internal/auth"
	"github.com/your-org/gps-platform/internal/config"
	"github.com/your-org/gps-platform/internal/listener"
	"github.com/your-org/gps-platform/internal/protocol/gt06"
	"github.com/your-org/gps-platform/internal/session"
)

type Server struct {
	cfg      *config.Config
	auth     auth.Service
	sessions *session.Manager
}

func New(
	cfg *config.Config,
) *Server {

	return &Server{
		cfg: cfg,

		auth: &auth.Mock{},

		sessions: session.New(),
	}

}

func (s *Server) Start(
	ctx context.Context,
) error {

	var wg sync.WaitGroup

	tcpAddr := fmt.Sprintf(
		":%d",
		s.cfg.Server.TCPPort,
	)

	udpAddr := fmt.Sprintf(
		":%d",
		s.cfg.Server.UDPPort,
	)

	tcp := listener.NewTCP(tcpAddr)
	udp := listener.NewUDP(udpAddr)

	wg.Add(1)

	go func() {
		defer wg.Done()

		if err := tcp.Start(
			ctx,
			s.handleTCP,
		); err != nil {

			log.Println(err)
		}
	}()

	wg.Add(1)

	go func() {
		defer wg.Done()

		if err := udp.Start(
			ctx,
			s.handleUDP,
		); err != nil {

			log.Println(err)
		}
	}()

	<-ctx.Done()

	wg.Wait()

	return nil

}

func (s *Server) handleTCP(
	conn net.Conn,
) {
	defer conn.Close()

	log.Printf(
		"TCP connection: %s",
		conn.RemoteAddr(),
	)

	var currentIMEI string

	for {

		packet, err := gt06.ReadPacket(conn)
		if err != nil {

			if err == io.EOF {

				log.Printf(
					"client disconnected: %s",
					conn.RemoteAddr(),
				)

				if currentIMEI != "" {
					s.sessions.Remove(
						currentIMEI,
					)
				}

				return
			}

			log.Printf(
				"read error from %s: %v",
				conn.RemoteAddr(),
				err,
			)

			return
		}

		switch packet.Protocol {

		case 0x01:

			login, err :=
				gt06.ParseLogin(
					packet,
				)

			if err != nil {

				log.Printf(
					"login parse error: %v",
					err,
				)

				continue
			}

			if err :=
				s.auth.ValidateIMEI(
					context.Background(),
					login.IMEI,
				); err != nil {

				log.Printf(
					"imei validation failed: %v",
					err,
				)

				return
			}

			currentIMEI =
				login.IMEI

			s.sessions.Register(
				login.IMEI,
				conn.RemoteAddr().String(),
			)

			log.Printf(
				"GT06 LOGIN IMEI=%s",
				login.IMEI,
			)

			log.Printf(
				"Active Sessions=%d",
				s.sessions.Count(),
			)

			ack :=
				gt06.BuildLoginACK(
					packet.Serial,
				)

			_, _ =
				conn.Write(
					ack,
				)

		case 0x08:

			_, err :=
				gt06.ParseHeartbeat(
					packet,
				)

			if err != nil {
				continue
			}

			if currentIMEI != "" {
				s.sessions.Touch(
					currentIMEI,
				)
			}

			log.Printf(
				"GT06 HEARTBEAT serial=%d",
				packet.Serial,
			)

			ack :=
				gt06.BuildHeartbeatACK(
					packet.Serial,
				)

			_, _ =
				conn.Write(
					ack,
				)

		case 0x12:

			gps, err :=
				gt06.ParseGPS(
					packet,
				)

			if err != nil {

				log.Printf(
					"gps parse error: %v",
					err,
				)

				continue
			}

			log.Printf(
				"GT06 GPS payload=%d bytes",
				len(gps.Raw),
			)

		case 0x13:

			status, err :=
				gt06.ParseStatus(
					packet,
				)

			if err != nil {

				log.Printf(
					"status parse error: %v",
					err,
				)

				continue
			}

			log.Printf(
				"GT06 STATUS payload=%d bytes",
				len(status.Raw),
			)

		case 0x16:

			alarm, err :=
				gt06.ParseAlarm(
					packet,
				)

			if err != nil {

				log.Printf(
					"alarm parse error: %v",
					err,
				)

				continue
			}

			log.Printf(
				"GT06 ALARM payload=%d bytes",
				len(alarm.Raw),
			)

		default:

			log.Printf(
				"GT06 Protocol 0x%02X",
				packet.Protocol,
			)
		}
	}

}

func (s *Server) handleUDP(
	packet []byte,
	remote *net.UDPAddr,
) {

	log.Printf(
		"UDP packet %d bytes from %s",
		len(packet),
		remote.String(),
	)

}
