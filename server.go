package ClipProtocol

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"fmt"
	"log"
	"net"
	"time"
)

const (
	ClearTimeOut = 3 * time.Minute
)

type ProtocolServer struct {
	Conn *net.UDPConn
	//ClientAddr    *net.UDPAddr //todo Beta
	CPP           ProtocolPacket
	DataMap       map[uint64]*HandlerData
	quit          chan int
	dataTransOver chan int
	Result        string

	whiteClient map[string][32]byte // 客户端白名单 客户端名称:解密密钥
}

type HandlerData struct {
	PacketSlice []DataOfPacket
	Check       map[uint64]bool
}

func NewServer(address string) *ProtocolServer {
	udpAddr, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		log.Fatal(err)
		return nil
	}
	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		log.Fatal(err)
		return nil
	}
	return &ProtocolServer{
		Conn:          conn,
		CPP:           ProtocolPacket{},
		DataMap:       map[uint64]*HandlerData{},
		quit:          make(chan int, 1),
		dataTransOver: make(chan int, 1),
		whiteClient:   map[string][32]byte{},
	}
}

func (CPS *ProtocolServer) Run(handler func(string)) {
	defer CPS.Conn.Close()
	go CPS.clearMem(ClearTimeOut)
	for {
		select {
		case <-CPS.quit:
			return

		case <-CPS.dataTransOver:
			handler(CPS.Result)
			CPS.Result = ""
		default:
			CPS.run()
		}
	}
}

func (CPS *ProtocolServer) HandlerDataPacket(packet Packet) {
	err, packetID, packetNum, packetCount, Flag, Data := CPS.CPP.parsePacket(packet)
	if err != nil {
		return
	}

	if Flag == StopCmdPacketFlag { //处理终止命令包
		CPS.quit <- 1
		return
	}

	//处理数据包
	v, exists := CPS.DataMap[packetID]
	if !exists {
		CPS.DataMap[packetID] = &HandlerData{
			PacketSlice: make([]DataOfPacket, packetCount),
			Check:       make(map[uint64]bool, packetCount),
		}
		CPS.DataMap[packetID].PacketSlice[packetNum] = Data
		CPS.DataMap[packetID].Check[packetNum] = true
	} else {
		// 判断packetNum的包是否已经接收过
		if v.Check[packetNum] {
			return
		} else {
			v.Check[packetNum] = true
			v.PacketSlice[packetNum] = Data
		}
	}

	if uint64(len(CPS.DataMap[packetID].Check)) == packetCount {
		str := CPS.CPP.genStringDataOfFromPacketSlice(CPS.DataMap[packetID].PacketSlice)
		CPS.dataTransOver <- 1
		// 解密数据
		data, _ := CPS.decryptData([]byte(str))
		CPS.Result = string(data)
		delete(CPS.DataMap, packetID)
	}
}

func (CPS *ProtocolServer) run() {
	buf := make([]byte, MaxClipProtocolPacketSize)
	n, addr, err := CPS.Conn.ReadFromUDP(buf)
	fmt.Println(addr) //todo Beta
	//CPS.ClientAddr = addr //todo Beta
	if err != nil {
		fmt.Println(err)
		return
	}
	packet := buf[:n]
	CPS.HandlerDataPacket(packet)
}

// 清理 ClearTimeOut 分钟以前接收的数据
func (CPS *ProtocolServer) clearMem(timeout time.Duration) {
	for {
		select {
		case <-time.After(timeout):
			if len(CPS.DataMap) == 0 {
				continue
			}
			//fmt.Println("清理前", len(CPS.DataMap))
			OldPacketID := uint64(time.Now().Add(timeout).Unix())
			for packetID := range CPS.DataMap {
				if packetID < OldPacketID {
					delete(CPS.DataMap, packetID)
				}
			}
			//fmt.Println("清理后", len(CPS.DataMap))
		}
	}
}

func (CPS *ProtocolServer) LoadWhiteClient(whitelist map[string][32]byte) {
	CPS.whiteClient = whitelist
}

func (CPS *ProtocolServer) decryptData(ciphertext []byte) ([]byte, error) {
	nameLen := int(ciphertext[0])
	name := string(ciphertext[1 : 1+nameLen])
	key, ok := CPS.whiteClient[name]
	if !ok {
		return nil, errors.New("client not in white list")
	}

	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}

	// 提取 nonce 和密文
	nonce := ciphertext[1+nameLen : 1+nameLen+16]
	actualCiphertext := ciphertext[1+nameLen+16:]

	stream := cipher.NewCTR(block, nonce)
	plaintext := make([]byte, len(ciphertext)-1-nameLen-16)
	stream.XORKeyStream(plaintext, actualCiphertext)
	return plaintext, nil
}
