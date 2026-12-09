package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"time"
)

func main() {
	serverAddr := "127.0.0.1:3478"

	// Build a valid 20-byte STUN Binding Request
	packet := make([]byte, 20)
	binary.BigEndian.PutUint16(packet[0:2], 0x0001)     // Message Type: Binding Request
	binary.BigEndian.PutUint16(packet[2:4], 0x0000)     // Message Length: 0
	binary.BigEndian.PutUint32(packet[4:8], 0x2112A442) // Magic Cookie
	copy(packet[8:20], []byte("test-tx-id12"))          // Any 12 bytes for Transaction ID

	// 1. Test UDP
	udpConn, err := net.DialTimeout("udp", serverAddr, 2*time.Second)
	if err != nil {
		log.Fatalf("UDP dial error: %v", err)
	}
	defer udpConn.Close()

	_, err = udpConn.Write(packet)
	if err != nil {
		log.Fatalf("UDP write error: %v", err)
	}
	fmt.Println("Sent 20-byte STUN packet over UDP")

	// 2. Test TCP
	tcpConn, err := net.DialTimeout("tcp", serverAddr, 2*time.Second)
	if err != nil {
		log.Fatalf("TCP dial error: %v", err)
	}
	defer tcpConn.Close()

	_, err = tcpConn.Write(packet)
	if err != nil {
		log.Fatalf("TCP write error: %v", err)
	}
	fmt.Println("Sent 20-byte STUN packet over TCP")
}
