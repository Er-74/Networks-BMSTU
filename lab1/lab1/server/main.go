// Сервер обслуживает каждое TCP-соединение в отдельной горутине.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"time"

	"lab1/protocol"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "адрес и порт сервера")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		return
	}
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("Не удалось открыть %s: %v", *addr, err)
	}
	defer listener.Close()
	log.Printf("Сервер слушает %s", listener.Addr())
	serve(listener)
}

func serve(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			log.Printf("Ошибка приёма соединения: %v", err)
			time.Sleep(200 * time.Millisecond)
			continue
		}
		go serveClient(conn)
	}
}

func serveClient(conn net.Conn) {
	logger := log.New(log.Writer(), "["+conn.RemoteAddr().String()+"] ", log.LstdFlags|log.Lmsgprefix)
	logger.Print("Соединение установлено")
	defer func() {
		if err := conn.Close(); err != nil {
			logger.Printf("Ошибка закрытия: %v", err)
		}
		logger.Print("Соединение закрыто")
	}()

	reader := protocol.NewReader(conn)
	expected := uint64(1)
	for {
		if err := conn.SetReadDeadline(time.Now().Add(5 * time.Minute)); err != nil {
			logger.Printf("Ошибка установки времени чтения: %v", err)
			return
		}
		line, err := protocol.ReadLine(reader)
		switch err {
		case io.EOF:
			return
		case bufio.ErrBufferFull:
			logger.Printf("Получено слишком длинное сообщение (лимит %d байт)", protocol.MaxLine)
			send(conn, protocol.Response{Type: protocol.Failure, ID: expected, Code: protocol.TooLarge}, logger)
			return
		}
		if err != nil {
			logger.Printf("Ошибка чтения: %v", err)
			return
		}
		resp := answer(line, expected, logger)
		if err := send(conn, resp, logger); err != nil {
			return
		}
		if resp.Type == protocol.Result {
			expected++
		}
	}
}

func answer(line []byte, expected uint64, logger *log.Logger) protocol.Response {
	req, err := protocol.ParseRequest(line)
	resp := protocol.Response{Type: protocol.Failure, ID: expected}
	if err != nil {
		logger.Printf("Получен некорректный запрос %q: %v", line, err)
		resp.Code = protocol.InvalidRequest
		return resp
	}
	logger.Printf("Получено: type=%s id=%d number=%d", req.Type, req.ID, req.Number)
	switch {
	case req.ID != expected:
		logger.Printf("Нарушен порядок: получен id=%d, ожидался id=%d", req.ID, expected)
		resp.Code = protocol.UnexpectedID
	case req.Number == 0:
		logger.Print("У нуля нет конечного разложения на простые множители")
		resp.Code = protocol.Zero
	default:
		resp.Type = protocol.Result
		resp.Factors = primeFactors(req.Number)
	}
	return resp
}

func send(conn net.Conn, resp protocol.Response, logger *log.Logger) error {
	if err := conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		logger.Printf("Ошибка установки времени записи: %v", err)
		return err
	}
	data, err := json.Marshal(resp)
	if err != nil {
		logger.Printf("Ошибка формирования ответа: %v", err)
		return err
	}
	if _, err := conn.Write(append(data, '\n')); err != nil {
		logger.Printf("Ошибка отправки: %v", err)
		return err
	}
	logger.Printf("Отправлено: %s", data)
	return nil
}

// primeFactors возвращает разложение модуля ненулевого числа.
func primeFactors(number int32) []int32 {
	// Модуль минимального int32 равен 2147483648 и не помещается в int32.
	n := int64(number)
	if n < 0 {
		n = -n
	}
	factors := make([]int32, 0)
	for d := int64(2); d*d <= n; d++ {
		for n%d == 0 {
			factors = append(factors, int32(d))
			n /= d
		}
	}
	// Если остался множитель больше 1, у него уже нет делителей до √n.
	if n > 1 {
		factors = append(factors, int32(n))
	}
	return factors
}
