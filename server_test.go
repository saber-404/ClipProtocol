package ClipProtocol

import (
	"fmt"
	"testing"
)

func TestStartServer(t *testing.T) {
	server := NewServer("0.0.0.0:9000")
	server.LoadWhiteClient(map[string][32]byte{"test": {1, 2, 3, 4, 5, 6}})
	server.Run(HandlerFunc)
}

func HandlerFunc(str string) {
	fmt.Println("1:  ", str)
}
