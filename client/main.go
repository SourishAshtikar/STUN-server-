package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"os"
	"stun-server/internal"
	"time"
)

func main() {
	// Load .env file
	if err := internal.LoadEnv(".env"); err != nil {
		log.Fatal("Error loading .env file:", err)
	}
	serverAddr := os.Getenv("SERVER_ADDRESS")

	// Build a valid 20-byte STUN Binding Request
	packet := make([]byte, 20)
	binary.BigEndian.PutUint16(packet[0:2], 0x0001)     // Message Type: Binding Request
	binary.BigEndian.PutUint16(packet[2:4], 0x0000)     // Message Length: 0
	binary.BigEndian.PutUint32(packet[4:8], 0x2112A442) // Magic Cookie
	copy(packet[8:20], []byte("test-tx-id12"))          // 12-byte Transaction ID

	// 1. Test UDP
	udpConn, err := net.DialTimeout("udp", serverAddr, 2*time.Second)
	if err != nil {
		log.Fatalf("UDP dial error: %v", err)
	}
	defer udpConn.Close()

	if _, err = udpConn.Write(packet); err != nil {
		log.Fatalf("UDP write error: %v", err)
	}
	fmt.Println("Sent 20-byte STUN packet over UDP")

	// Receive UDP response
	udpConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	udpBuf := make([]byte, 1024)
	n, err := udpConn.Read(udpBuf)
	if err != nil {
		log.Fatalf("UDP read error: %v", err)
	}
	fmt.Printf("UDP Response: %s", string(udpBuf[:n]))

	// 2. Test TCP
	tcpConn, err := net.DialTimeout("tcp", serverAddr, 2*time.Second)
	if err != nil {
		log.Fatalf("TCP dial error: %v", err)
	}
	defer tcpConn.Close()

	if _, err = tcpConn.Write(packet); err != nil {
		log.Fatalf("TCP write error: %v", err)
	}
	fmt.Println("Sent 20-byte STUN packet over TCP")

	// Receive TCP response
	tcpConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	tcpBuf := make([]byte, 1024)
	n, err = tcpConn.Read(tcpBuf)
	if err != nil {
		log.Fatalf("TCP read error: %v", err)
	}
	fmt.Printf("TCP Response: %s", string(tcpBuf[:n]))
}
