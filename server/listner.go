package main

import (
	"fmt"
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
	buffer := make([]byte, 1500) //Create a 1500 bytes buffer to read incoming UDP packets
	for {
		n, addr, err := conn.ReadFrom(buffer)
		if err != nil {
			log.Println("Error reading from UDP connection:", err)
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
			log.Fatal("Error Accepting TCP Connection: %v", err)
		}
		go handleTCPConnection(conn)
	}
}

func handleTCPConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("New TCP connection from", conn.RemoteAddr())
}

func processSTUNMessage(packet []byte, addr net.Addr, conn net.PacketConn) {
	fmt.Printf("Received %d bytes from %s\n", len(packet), addr)
}

func main() {
	listener(":3478", ":3478")
	log.Printf("STUN server is running on TCP and UDP port 3478")
}
