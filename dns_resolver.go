package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {

	dnsServer := "1.1.1.1:53"

	conn, err := net.Dial("udp", dnsServer)

	if err != nil {
		panic(err)
	}

	arg := os.Args[1]

	result := encodeBytes(arg)

	fmt.Println("Sending DNS query for domain:", arg)

	_, err = conn.Write(result)
	if err != nil {
		log.Fatalf("Failed to send: %v", err)
	}

	reply := make([]byte, 512)

	n, err := conn.Read(reply)
	if err != nil {
		log.Fatalf("Failed to read: %v", err)
	}

	// Slice the reply to the actual number of bytes read.
	// 512 is the maximum size of a DNS response over UDP, but the actual response may be smaller, so we slice.
	responseData := reply[:n]

	fmt.Printf("Received %d bytes from the server.\n", n)
	fmt.Printf("Raw Hex Response: %x\n", responseData)

	fmt.Printf("Parsing the response...\n")
	parseResponse(responseData)

	conn.Close()
}

func parseResponse(response []byte) {
	// Stitch together the flag data into a single byte slice
	flags := binary.BigEndian.Uint16(response[2:4])

	// 0 - hide, F - open
	rcode := flags & 0x000F

	err := checkForError(int(rcode))
	if err != nil {
		os.Exit(1)
	}

	fmt.Printf("Response Code: %d (No error)\n", rcode)

	// Skipping question section to get to the answer section
	offset := 12
	answerSection := skipQuestionSection(response[offset:])

	// It's rigid
	ipAddress := answerSection[12:16]
	ipString := strings.Join([]string{fmt.Sprintf("%d", ipAddress[0]), fmt.Sprintf("%d", ipAddress[1]), fmt.Sprintf("%d", ipAddress[2]), fmt.Sprintf("%d", ipAddress[3])}, ".")

	fmt.Println("Resolved IP Address:", ipString)
}

func skipQuestionSection(response []byte) []byte {
	for {
		// Read the length of the next label
		length := int(response[0])
		if length == 0 {
			break
		}
		// Skip the label and the following byte
		response = response[length+1:]
	}

	// Skip the null byte and the type and class fields (4 bytes)
	return response[5:]
}

// will refactor this later to format the response in a more readable way
func formatResponse(response []byte) {

}

func checkForError(rcode int) error {
	if rcode != 0 {
		// 3. Figure out which specific error happened
		switch rcode {
		case 1:
			return fmt.Errorf("DNS Exception: Format Error (The server didn't understand our packet)")
		case 2:
			return fmt.Errorf("DNS Exception: Server Failure (The server had an internal crash)")
		case 3:
			return fmt.Errorf("DNS Exception: NXDOMAIN (The domain name does not exist)")
		case 5:
			return fmt.Errorf("DNS Exception: Refused (The server blocked our query)")
		default:
			return fmt.Errorf("DNS Exception: Unknown error code %d encountered", rcode)
		}
	}
	return nil
}

func encodeBytes(domain string) []byte {
	domainBytes := domain2Bytes(domain)
	buf := new(bytes.Buffer)

	// Header
	buf.Write([]byte{0x00, 0x00}) // Transaction ID
	buf.Write([]byte{0x01, 0x00}) // Flags
	buf.Write([]byte{0x00, 0x01}) // Questions
	buf.Write([]byte{0x00, 0x00}) // Answer RRs
	buf.Write([]byte{0x00, 0x00}) // Authority RRs
	buf.Write([]byte{0x00, 0x00}) // Additional RRs

	// Question Section
	buf.Write(domainBytes)
	buf.Write([]byte{0x00, 0x01}) // Type A
	buf.Write([]byte{0x00, 0x01}) // Class IN

	return buf.Bytes()

}

func domain2Bytes(domain string) []byte {
	buf := new(bytes.Buffer)

	parts := strings.Split(domain, ".")

	for _, part := range parts {
		buf.WriteByte(byte(len(part)))
		buf.WriteString(part)
	}

	// Add a null byte to indicate the end of the domain name
	buf.WriteByte(0x00)

	return buf.Bytes()
}
