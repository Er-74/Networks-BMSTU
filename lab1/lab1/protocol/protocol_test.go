package protocol

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestReadLine(t *testing.T) {
	first := strings.Repeat("x", MaxLine-1)
	r := NewReader(strings.NewReader(first + "\nsecond\npartial"))
	for _, want := range []string{first, "second"} {
		line, err := ReadLine(r)
		if err != nil || string(line) != want {
			t.Fatalf("ReadLine: %q, %v", line, err)
		}
	}
	if _, err := ReadLine(r); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("обрыв внутри строки: %v", err)
	}
	r = NewReader(strings.NewReader(first + "x\n"))
	if _, err := ReadLine(r); !errors.Is(err, bufio.ErrBufferFull) {
		t.Errorf("слишком длинная строка: %v", err)
	}
}

func TestRequest(t *testing.T) {
	req, err := ParseRequest([]byte(` { "number": -84, "id": 1, "type": "factor" }`))
	if err != nil || req != (Request{Type: Factor, ID: 1, Number: -84}) {
		t.Fatalf("корректный запрос: %+v, %v", req, err)
	}
	for _, line := range []string{
		"", "null", "[]", "{",
		`{"type":"factor","id":1,"number":5}{}`,
		`{"type":"result","id":1,"number":5}`,
		`{"type":"factor","id":1}`,
		`{"type":"factor","id":1,"number":5,"extra":0}`,
		`{"type":"factor","id":1,"ID":1,"number":5}`,
		`{"type":"factor","id":1,"id":2,"number":5}`,
		`{"type":"factor","id":1,"\u0069d":2,"number":5}`,
		`{"type":"factor","id":-1,"number":5}`,
		`{"type":"factor","id":null,"number":5}`,
		`{"type":"factor","id":1,"Number":5}`,
		`{"type":"factor","id":1,"number":null}`,
		`{"type":"factor","id":1,"number":"5"}`,
		`{"type":"factor","id":1,"number":2.5}`,
		`{"type":"factor","id":1,"number":2147483648}`,
		`{"type":"factor","id":1,"number":-2147483649}`,
		`{"type":"` + "\xff" + `","id":1,"number":5}`,
	} {
		if _, err := ParseRequest([]byte(line)); err == nil {
			t.Errorf("принят неверный запрос %q", line)
		}
	}
}

func TestResponse(t *testing.T) {
	req := Request{Type: Factor, ID: 2, Number: -12}
	if _, err := ParseResponse([]byte(`{"type":"result","id":2,"factors":[2,2,3]}`), req); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseResponse([]byte(`{"type":"error","id":1,"code":"unexpected_id"}`), req); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		`{"type":"result","id":1,"factors":[2,2,3]}`,
		`{"type":"factor","id":2,"factors":[2,2,3]}`,
		`{"type":"result","id":2,"factors":[2,2,3],"code":""}`,
		`{"type":"result","id":2,"factors":[3,2,2]}`,
		`{"type":"result","id":2,"factors":[3,4]}`,
		`{"type":"result","id":2,"factors":[2,3]}`,
		`{"type":"result","id":2,"factors":[2,2,5]}`,
		`{"type":"result","id":2,"factors":[1,2,2,3]}`,
		`{"type":"result","id":2,"factors":[0]}`,
		`{"type":"result","id":2,"factors":[null,2,3]}`,
		`{"type":"error","id":2,"code":"unknown"}`,
		`{"type":"error","id":2,"code":"unexpected_id"}`,
		`{"type":"error","id":2,"code":"zero"}`,
	} {
		if _, err := ParseResponse([]byte(line), req); err == nil {
			t.Errorf("принят неверный ответ %q", line)
		}
	}
	req.Number = 1
	if _, err := ParseResponse([]byte(`{"type":"result","id":2,"factors":null}`), req); err == nil {
		t.Error("ожидался пустой массив, получен null")
	}
}
