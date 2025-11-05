package ClipProtocol

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

type ProtocolClient struct {
	CPP ProtocolPacket

	name string
	key  [32]byte
}

func NewClient(name string, key [32]byte) (*ProtocolClient, error) {
	if len(name) > 16 {
		return nil, fmt.Errorf("name too long")
	}

	return &ProtocolClient{
		name: name,
		key:  key,
	}, nil
}

func (cpc *ProtocolClient) SendData(port int, data string) {
	address := fmt.Sprintf("255.255.255.255:%d", port)
	conn, err := net.Dial("udp", address)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer conn.Close()

	// 加密
	encryptedData, err := cpc.encryptData([]byte(data))
	if err != nil {
		log.Fatal(err)
		return
	}

	packetID := uint64(time.Now().Unix())
	packets, err := cpc.CPP.genPacketSliceFromString(packetID, string(encryptedData))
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
	n, err := conn.Write(packet)
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Println("SendStopCmd:", n, "bytes")
}

func (cpc *ProtocolClient) encryptData(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(cpc.key[:])
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, 16)
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// 创建 CTR 加密器
	stream := cipher.NewCTR(block, nonce)
	// 分配密文空间 (nonce + 密文)
	ciphertext := make([]byte, len(nonce)+len(plaintext))
	// 将 nonce 复制到密文开头
	copy(ciphertext[:len(nonce)], nonce)
	// 执行加密
	stream.XORKeyStream(ciphertext[len(nonce):], plaintext)
	header := append([]byte{uint8(len(cpc.name))}, cpc.name...)
	return append(header, ciphertext...), nil
}
