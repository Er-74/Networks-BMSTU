package main

import (
	"encoding/json"
	"fmt"
	"net"
	"slices"
	"testing"
	"time"

	"lab1/protocol"
)

func TestReconnect(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	// Сервер успевает обработать первый запрос, но обрывает второй ответ.
	// В новом соединении клиент должен повторить второе число с id=1.
	done := make(chan error, 1)
	go func() {
		c := client{addr: listener.Addr().String()}
		defer c.close()
		if _, err := c.factor(5); err != nil {
			done <- err
			return
		}
		got, err := c.factor(12)
		if err == nil && !slices.Equal(got, []int32{2, 2, 3}) {
			err = fmt.Errorf("неверное разложение: %v", got)
		}
		done <- err
	}()

	var conn net.Conn
	var dec *json.Decoder
	for _, step := range []struct {
		id     uint64
		number int32
		reply  string
	}{
		{1, 5, `{"type":"result","id":1,"factors":[5]}` + "\n"},
		{2, 12, `{"type":"res`},
		{1, 12, `{"type":"result","id":1,"factors":[2,2,3]}` + "\n"},
	} {
		if step.id == 1 {
			listener.(*net.TCPListener).SetDeadline(time.Now().Add(3 * time.Second))
			conn, err = listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			conn.SetDeadline(time.Now().Add(3 * time.Second))
			dec = json.NewDecoder(conn)
		}
		var req protocol.Request
		if err := dec.Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Type != protocol.Factor || req.ID != step.id || req.Number != step.number {
			t.Fatalf("неожиданный запрос: %+v", req)
		}
		if _, err := fmt.Fprint(conn, step.reply); err != nil {
			t.Fatal(err)
		}
		if step.id == 2 {
			conn.Close()
		}
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
