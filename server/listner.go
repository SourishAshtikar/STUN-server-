package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
)

func listener(tcpAddr, udpAddr string) {
	var wg sync.WaitGroup

	// Start TCP listener if an address is provided
	if tcpAddr != "" {
		tcpListener, err := net.Listen("tcp", tcpAddr)

		if err != nil {
			log.Fatalf("Error starting TCP listener: %v", err)
		}

		defer tcpListener.Close()
		defer log.Println("TCP listener closed")
		log.Printf("STUN TCP listening on %s", tcpAddr)

		wg.Add(1)

		go func() {
			defer wg.Done()
			handleTCPListener(tcpListener)
		}()
	}

	// Start UDP listener if an address is provided
	if udpAddr != "" {
		udpListener, err := net.ListenPacket("udp", udpAddr)

		if err != nil {
			log.Fatalf("Error starting UDP listener: %v", err)
		}

		defer udpListener.Close()
		defer log.Println("UDP listener closed")
		log.Printf("STUN UDP listening on %s", udpAddr)

		wg.Add(1)

		go func() {
			defer wg.Done()
			handleUDPConnection(udpListener)
		}()
	}

	// Block until listeners finish (prevents defer Close() from running immediately)
	wg.Wait()
}

func handleUDPConnection(conn net.PacketConn) {
	//Create a buffer to read inccoming UDP packets of size 1550 Bytes
	buffer := make([]byte, 1500)
	stunBindingRequest := []byte{0x00, 0x01}

	for {
		n, addr, err := conn.ReadFrom(buffer)
		if err != nil {
			log.Println("Error reading from UDP connection:", err)
			continue
		}

		// Validate on buffer BEFORE allocating a new slice
		if n < 20 || !bytes.Equal(buffer[0:2], stunBindingRequest) {
			log.Println("Invalid or too short STUN packet from", addr)
			continue
		}

		packet := make([]byte, n)
		copy(packet, buffer[:n])
		go processSTUNMessage(packet, addr, conn)
	}
}

func handleTCPListener(l net.Listener) {
	for {
		conn, err := l.Accept()
		if err != nil {
			log.Printf("Error accepting TCP connection: %v\n", err)
			continue
		}
		go handleTCPConnection(conn)
	}
}

func handleTCPConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("New TCP connection from", conn.RemoteAddr())

	// Read at least the 20-byte STUN header so the client doesn't get a TCP RST
	header := make([]byte, 20)
	if _, err := io.ReadFull(conn, header); err != nil {
		log.Println("Failed reading TCP STUN header:", err)
		return
	}

	if !bytes.Equal(header[0:2], []byte{0x00, 0x01}) {
		log.Println("Invalid TCP STUN message type from", conn.RemoteAddr())
		return
	}

	conn.Write([]byte("Your Public IP is: " + conn.RemoteAddr().String() + "\n"))
}

func processSTUNMessage(packet []byte, addr net.Addr, conn net.PacketConn) {
	fmt.Printf("Received %d bytes from %s\n", len(packet), addr)
	conn.WriteTo([]byte("Your Public IP is: "+addr.String()+"\n"), addr)
}

func main() {
	listener(":3478", ":3478")
	log.Printf("STUN server is running on TCP and UDP port 3478")
}
