// Package protocol описывает текстовый протокол разложения целого числа.
//
// По TCP передаются строки UTF-8. Одна строка содержит один JSON-объект
// и завершается LF. Клиент отправляет один запрос и ждёт один ответ.
// Нумерация начинается с 1 на каждом новом соединении. Только ответ
// result увеличивает ожидаемый номер на 1. Закрытие TCP завершает сеанс.
package protocol

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"unicode/utf8"
)

// MaxLine ограничивает размер одного сообщения в байтах вместе с LF.
const MaxLine = 1024

// Значения поля type определяют направление и назначение сообщения.
const (
	Factor  = "factor" // Клиент запрашивает разложение.
	Result  = "result" // Сервер возвращает простые множители.
	Failure = "error"  // Сервер отклоняет запрос.
)

// Request — единственное сообщение клиента.
type Request struct {
	Type   string `json:"type"`   // Всегда "factor".
	ID     uint64 `json:"id"`     // Порядковый номер запроса в этом соединении.
	Number int32  `json:"number"` // Ненулевое число. Знак не влияет на множители.
}

// Response — ответ сервера. Поля factors и code взаимоисключающие.
type Response struct {
	Type    string    `json:"type"`             // "result" или "error".
	ID      uint64    `json:"id"`               // При ошибке — номер, которого ждал сервер.
	Factors []int32   `json:"factors,omitzero"` // Для result — по возрастанию с повторами, для ±1 — [].
	Code    ErrorCode `json:"code,omitempty"`   // Для error — одна из причин отказа ниже.
}

// ErrorCode — код ошибки. После too_large сервер закрывает соединение.
// В остальных случаях можно исправить запрос и повторить его с тем же id.
type ErrorCode string

const (
	InvalidRequest ErrorCode = "invalid_request" // Неверный JSON, поля или тип сообщения.
	UnexpectedID   ErrorCode = "unexpected_id"   // Пропущен или повторён номер запроса.
	Zero           ErrorCode = "zero"            // У нуля нет конечного разложения.
	TooLarge       ErrorCode = "too_large"       // Превышен MaxLine.
)

// NewReader создаёт буфер для одного соединения. Его используют до конца
// сеанса, чтобы не потерять начало следующей строки, уже прочитанное из TCP.
func NewReader(r io.Reader) *bufio.Reader {
	return bufio.NewReaderSize(r, MaxLine)
}

// ReadLine возвращает строку без LF. Слишком длинная строка даёт
// bufio.ErrBufferFull, а разрыв посреди сообщения — io.ErrUnexpectedEOF.
func ReadLine(r *bufio.Reader) ([]byte, error) {
	line, err := r.ReadSlice('\n')
	if err == io.EOF && len(line) > 0 {
		return nil, io.ErrUnexpectedEOF
	}
	if err != nil {
		return nil, err
	}
	return line[:len(line)-1], nil
}

// checkFields вызывается после json.Unmarshal, когда синтаксис уже проверен.
// Стандартный декодер допускает другой регистр ключей, игнорирует лишние
// поля и может молча заменить значение при дубликате. Здесь это ошибки.
func checkFields(line []byte, required ...string) error {
	if !utf8.Valid(line) {
		return errors.New("некорректный UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	if start, err := dec.Token(); err != nil || start != json.Delim('{') {
		return errors.New("ожидался JSON-объект")
	}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok {
			return errors.New("ожидалось имя поля")
		}
		i := slices.Index(required, key)
		if i < 0 {
			return fmt.Errorf("лишнее или повторное поле %q", key)
		}
		required = slices.Delete(required, i, i+1)
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
		if bytes.Equal(value, []byte("null")) {
			return fmt.Errorf("поле %q не может быть null", key)
		}
	}
	if len(required) > 0 {
		return fmt.Errorf("отсутствует поле %q", required[0])
	}
	return nil
}

// ParseRequest проверяет формат и тип запроса. Номер и допустимость
// значения проверяет сервер, чтобы различать причины отказа.
func ParseRequest(line []byte) (Request, error) {
	var req Request
	if err := json.Unmarshal(line, &req); err != nil {
		return Request{}, err
	}
	if err := checkFields(line, "type", "id", "number"); err != nil {
		return Request{}, err
	}
	if req.Type != Factor {
		return Request{}, fmt.Errorf("неизвестный тип запроса %q", req.Type)
	}
	return req, nil
}

// ParseResponse проверяет и формат, и соответствие ответа текущему запросу.
func ParseResponse(line []byte, req Request) (Response, error) {
	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		return Response{}, err
	}
	// При нарушении порядка сервер сообщает ожидаемый id вместо присланного.
	if resp.Type == Failure && resp.Code == UnexpectedID {
		if resp.ID == 0 || resp.ID == req.ID {
			return Response{}, errors.New("противоречивый ответ unexpected_id")
		}
	} else if resp.ID != req.ID {
		return Response{}, fmt.Errorf("получен id=%d, ожидался id=%d", resp.ID, req.ID)
	}
	switch resp.Type {
	case Result:
		if err := checkFields(line, "type", "id", "factors"); err != nil {
			return Response{}, err
		}
		if !validFactors(req.Number, resp.Factors) {
			return Response{}, errors.New("неверная последовательность простых множителей")
		}
	case Failure:
		if err := checkFields(line, "type", "id", "code"); err != nil {
			return Response{}, err
		}
		switch resp.Code {
		case Zero:
			if req.Number != 0 {
				return Response{}, errors.New("ошибка zero для ненулевого числа")
			}
		case InvalidRequest, UnexpectedID, TooLarge:
		default:
			return Response{}, fmt.Errorf("неизвестный код ошибки %q", resp.Code)
		}
	default:
		return Response{}, fmt.Errorf("неизвестный тип ответа %q", resp.Type)
	}
	return resp, nil
}

// Делим исходное число, а не перемножаем присланные значения:
// даже заведомо неверный ответ не вызовет переполнения.
func validFactors(number int32, factors []int32) bool {
	n := int64(number)
	if n < 0 {
		n = -n
	}
	previous := int32(2)
	for _, p := range factors {
		if p < previous || n%int64(p) != 0 {
			return false
		}
		for d := int64(2); d*d <= int64(p); d++ {
			if int64(p)%d == 0 {
				return false
			}
		}
		n /= int64(p)
		previous = p
	}
	return n == 1
}
