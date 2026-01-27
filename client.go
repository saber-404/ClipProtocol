package ClipProtocol

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net"
	"time"
)

type ProtocolClient struct {
	CPP ProtocolPacket
	Key []byte
}

func NewClient(key []byte) *ProtocolClient {
	// 使用SHA256对key做hash运算 得到32位 []byte
	hashedKey := sha256.Sum256(key)
	return &ProtocolClient{Key: hashedKey[:]}
}

func (cpc *ProtocolClient) SendData(port int, data string) {
	address := fmt.Sprintf("255.255.255.255:%d", port)
	conn, err := net.Dial("udp", address)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer conn.Close()

	packetID := uint64(time.Now().Unix())

	encryptedData, err := cpc.CPP.Encrypt(cpc.Key, []byte(data))
	if err != nil {
		log.Fatal(err)
		return
	}

	packets, err := cpc.CPP.genPacketsFromData(packetID, encryptedData)
	if err != nil {
		log.Fatal(err)
		return
	}
	for _, packet := range packets {
		n, err := conn.Write(packet)
		if err != nil {
			return
		}
		fmt.Println("Sent:", n, "bytes")
	}
}

func (cpc *ProtocolClient) SendStopCmd(port int) {
	address := fmt.Sprintf("255.255.255.255:%d", port)
	conn, err := net.Dial("udp", address)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer conn.Close()

	packetID := time.Now().Unix()
	packet := cpc.CPP.genStopCmdPacket(uint64(packetID))
	_, err = conn.Write(packet)
	if err != nil {
		log.Fatal(err)
		return
	}
}
