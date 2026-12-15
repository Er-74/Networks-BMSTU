package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"reflect"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"lab1/protocol"
)

func TestPrimeFactors(t *testing.T) {
	for _, tc := range []struct {
		n    int32
		want []int32
	}{
		{1, []int32{}},
		{-1, []int32{}},
		{2, []int32{2}},
		{49, []int32{7, 7}},
		{-84, []int32{2, 2, 3, 7}},
		{360, []int32{2, 2, 2, 3, 3, 5}},
		{math.MaxInt32, []int32{math.MaxInt32}},
		{math.MinInt32, slices.Repeat([]int32{2}, 31)},
	} {
		got := primeFactors(tc.n)
		if got == nil || !slices.Equal(got, tc.want) {
			t.Errorf("primeFactors(%d) = %v, ожидалось %v", tc.n, got, tc.want)
		}
	}
}

func startServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	go serve(listener)
	return listener.Addr().String()
}

func connect(t *testing.T, addr string) net.Conn {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return conn
}

func TestSession(t *testing.T) {
	conn := connect(t, startServer(t))
	dec := json.NewDecoder(conn)
	for _, tc := range []struct {
		line string
		want protocol.Response
	}{
		{`{oops}`, protocol.Response{Type: "error", ID: 1, Code: "invalid_request"}},
		{`{"type":"factor","id":2,"number":5}`, protocol.Response{Type: "error", ID: 1, Code: "unexpected_id"}},
		{`{"type":"factor","id":1,"number":0}`, protocol.Response{Type: "error", ID: 1, Code: "zero"}},
		{`{"type":"factor","id":1,"number":12}`, protocol.Response{Type: "result", ID: 1, Factors: []int32{2, 2, 3}}},
		{`{"type":"factor","id":1,"number":12}`, protocol.Response{Type: "error", ID: 2, Code: "unexpected_id"}},
		{`{"type":"factor","id":2,"number":1}`, protocol.Response{Type: "result", ID: 2, Factors: []int32{}}},
		{strings.Repeat("x", protocol.MaxLine), protocol.Response{Type: "error", ID: 3, Code: "too_large"}},
	} {
		if _, err := fmt.Fprintln(conn, tc.line); err != nil {
			t.Fatal(err)
		}
		var got protocol.Response
		if err := dec.Decode(&got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("запрос %q: получено %+v, ожидалось %+v", tc.line, got, tc.want)
		}
	}
	// После ответа too_large сервер сразу закрывает сокет. Если в нём
	// остались непрочитанные байты, TCP может вернуть сброс вместо EOF.
	if err := dec.Decode(&protocol.Response{}); err != io.EOF && !errors.Is(err, syscall.ECONNRESET) {
		t.Errorf("после слишком длинной строки ожидалось закрытие соединения, получено %v", err)
	}
}

func TestIndependentClients(t *testing.T) {
	addr := startServer(t)
	first, second := connect(t, addr), connect(t, addr)
	// Пока первый клиент передаёт только начало запроса, второй получает ответ.
	if _, err := io.WriteString(first, `{"type":"factor",`); err != nil {
		t.Fatal(err)
	}
	reader := protocol.NewReader(second)
	for id := uint64(1); id <= 2; id++ {
		req := protocol.Request{Type: protocol.Factor, ID: id, Number: -84}
		if err := json.NewEncoder(second).Encode(req); err != nil {
			t.Fatal(err)
		}
		line, err := protocol.ReadLine(reader)
		if err != nil {
			t.Fatal(err)
		}
		got, err := protocol.ParseResponse(line, req)
		if err != nil || !slices.Equal(got.Factors, []int32{2, 2, 3, 7}) {
			t.Fatalf("ответ клиенту 2: %+v, %v", got, err)
		}
		if id == 1 {
			first.Close() // Обрыв в середине сообщения не должен влиять на второго.
		}
	}
}
