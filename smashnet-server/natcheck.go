package main

import (
	"encoding/binary"
	"net"
)

// NAT check server (nncs1/nncs2-lp1.n.n.srv.nintendo.net), UDP ports 10025 (primary) and
// 10125 (secondary). Protocol: 16-byte big-endian messages
//   [type][external port][external ip][server/local ip]
// Reference: kinnay/NintendoClients wiki, "NAT Check Server".
//
//   type 1, 4, 5, 101, 103 → reply from the same IP and port
//   type 3, 102            → reply from the same IP but the other port
//   type 2                 → reply from a different IP and port (needs -secondary-ip;
//                            without it we stay silent, which makes NEX assume a stricter
//                            NAT — safe, at worst a few more matches go through the relay)

const (
	natPrimaryPort   = 10025
	natSecondaryPort = 10125
)

type natSockets struct {
	primaryIP            net.IP
	pPrimary, pSecondary *net.UDPConn // primary IP, both ports
	sPrimary, sSecondary *net.UDPConn // secondary IP, both ports (optional)
}

func startNATCheck(publicIP, secondaryIP string) {
	ns := &natSockets{primaryIP: net.ParseIP(publicIP).To4()}
	var err error

	// The primary sockets listen on all interfaces so it also works behind a VPS's 1:1 NAT.
	if ns.pPrimary, err = net.ListenUDP("udp4", &net.UDPAddr{Port: natPrimaryPort}); err != nil {
		logf("ERROR", "Prueba de NAT: no se pudo abrir UDP %d: %v", natPrimaryPort, err)
		return
	}
	if ns.pSecondary, err = net.ListenUDP("udp4", &net.UDPAddr{Port: natSecondaryPort}); err != nil {
		logf("ERROR", "Prueba de NAT: no se pudo abrir UDP %d: %v", natSecondaryPort, err)
		return
	}

	if secondaryIP != "" {
		sip := net.ParseIP(secondaryIP).To4()
		// With a second IP, bind explicitly so replies leave from the right address.
		if a, err := net.ListenUDP("udp4", &net.UDPAddr{IP: sip, Port: natPrimaryPort + 1000}); err == nil {
			ns.sPrimary = a
		} else {
			logf("ERROR", "Prueba de NAT: la IP secundaria %s no está disponible en este servidor: %v", secondaryIP, err)
		}
		if b, err := net.ListenUDP("udp4", &net.UDPAddr{IP: sip, Port: natSecondaryPort + 1000}); err == nil {
			ns.sSecondary = b
		}
	}

	go ns.serve(ns.pPrimary, ns.pSecondary)
	go ns.serve(ns.pSecondary, ns.pPrimary)
	if ns.sPrimary != nil {
		logf("INFO", "Prueba de NAT en UDP %d y %d (con IP secundaria %s)", natPrimaryPort, natSecondaryPort, secondaryIP)
	} else {
		logf("INFO", "Prueba de NAT en UDP %d y %d (sin IP secundaria)", natPrimaryPort, natSecondaryPort)
	}
}

func (ns *natSockets) serve(conn, otherPort *net.UDPConn) {
	buf := make([]byte, 64)
	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}
		if n != 16 {
			logf("NAT", "Mensaje de %d bytes (se esperaban 16) desde %s, ignorado", n, maskIP(addr.IP))
			continue
		}
		msgType := binary.BigEndian.Uint32(buf[0:4])
		ip4 := addr.IP.To4()
		if ip4 == nil {
			continue
		}

		reply := make([]byte, 16)
		binary.BigEndian.PutUint32(reply[0:4], msgType)
		binary.BigEndian.PutUint32(reply[4:8], uint32(addr.Port))
		copy(reply[8:12], ip4)
		copy(reply[12:16], ns.primaryIP)

		var out *net.UDPConn
		switch msgType {
		case 1, 4, 5, 101, 103:
			out = conn
		case 3, 102:
			out = otherPort
		case 2:
			out = ns.sPrimary // nil without a secondary IP → no reply
		default:
			logf("NAT", "Tipo de mensaje desconocido %d desde %s", msgType, maskIP(ip4))
			continue
		}
		local := conn.LocalAddr().(*net.UDPAddr).Port
		if out == nil {
			logf("NAT", "Tipo %d recibido en el puerto %d desde %s: sin respuesta (necesita IP secundaria)", msgType, local, maskIP(ip4))
			continue
		}
		out.WriteToUDP(reply, addr)
		logf("NAT", "Tipo %d recibido en el puerto %d desde %s → respondido desde el puerto %d", msgType, local, maskIP(ip4), out.LocalAddr().(*net.UDPAddr).Port)
	}
}

// maskIP hides the last two octets of a player's IP in the logs.
func maskIP(ip net.IP) string {
	ip4 := ip.To4()
	if ip4 == nil {
		return "?"
	}
	return net.IPv4(ip4[0], ip4[1], 0, 0).String()[:len(net.IPv4(ip4[0], ip4[1], 0, 0).String())-3] + "x.x"
}
