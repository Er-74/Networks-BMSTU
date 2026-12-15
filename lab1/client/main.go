// Клиент поддерживает диалоговый режим и один запрос с флагом -n.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"lab1/protocol"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "адрес и порт сервера")
	number := flag.String("n", "", "разложить одно число и выйти")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*addr, *number); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}

func run(addr, number string) error {
	c := client{addr: addr}
	defer c.close()
	if number != "" {
		return c.calculate(number)
	}
	if err := c.connect(); err != nil {
		return err
	}
	fmt.Println("Подключено к", addr)
	fmt.Println("Введите целое число от -2147483648 до 2147483647. Для выхода введите exit.")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			return scanner.Err()
		}
		input := strings.TrimSpace(scanner.Text())
		switch input {
		case "exit", "quit":
			return nil
		case "":
			continue
		}
		if err := c.calculate(input); err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка:", err)
		}
	}
}

type client struct {
	addr   string
	conn   net.Conn
	reader *bufio.Reader
	nextID uint64
}

func (c *client) connect() error {
	conn, err := net.DialTimeout("tcp", c.addr, 3*time.Second)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к %s, проверьте запуск сервера: %w", c.addr, err)
	}
	c.conn = conn
	c.reader = protocol.NewReader(conn)
	c.nextID = 1
	return nil
}

func (c *client) close() {
	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
}

func (c *client) calculate(input string) error {
	n, err := strconv.ParseInt(input, 10, 32)
	if err != nil {
		return errors.New("нужно целое число от -2147483648 до 2147483647")
	}
	factors, err := c.factor(int32(n))
	if err != nil {
		return err
	}
	if len(factors) == 0 {
		fmt.Printf("У числа %d нет простых делителей.\n", n)
		return nil
	}
	fmt.Printf("%d = ", n)
	if n < 0 {
		fmt.Print("-1 × ")
	}
	for i, p := range factors {
		if i > 0 {
			fmt.Print(" × ")
		}
		fmt.Print(p)
	}
	fmt.Printf("\nПростые делители: %v\n", slices.Compact(factors))
	return nil
}

func (c *client) factor(number int32) ([]int32, error) {
	for attempt := 0; ; attempt++ {
		if c.conn == nil {
			if err := c.connect(); err != nil {
				return nil, err
			}
		}
		req := protocol.Request{Type: protocol.Factor, ID: c.nextID, Number: number}
		line, err := c.exchange(req)
		if err != nil {
			c.close()
			if errors.Is(err, bufio.ErrBufferFull) {
				return nil, errors.New("слишком длинный ответ сервера")
			}
			// Разложение не изменяет данные, поэтому при обрыве его
			// безопасно один раз запросить заново в новом соединении.
			if attempt == 0 {
				fmt.Fprintln(os.Stderr, "Связь потеряна, подключаюсь повторно…")
				continue
			}
			return nil, fmt.Errorf("ошибка обмена: %w", err)
		}
		resp, err := protocol.ParseResponse(line, req)
		if err != nil {
			c.close()
			return nil, fmt.Errorf("некорректный ответ сервера: %w", err)
		}
		if resp.Type == protocol.Failure {
			if resp.Code == protocol.Zero {
				return nil, errors.New("у нуля нет конечного разложения на простые множители")
			}
			c.close()
			if resp.Code == protocol.UnexpectedID {
				return nil, fmt.Errorf("сервер ждал id=%d, отправлен id=%d", resp.ID, req.ID)
			}
			return nil, fmt.Errorf("сервер отклонил запрос (%s)", resp.Code)
		}
		c.nextID++
		return resp.Factors, nil
	}
}

func (c *client) exchange(req protocol.Request) ([]byte, error) {
	if err := c.conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return nil, err
	}
	if err := json.NewEncoder(c.conn).Encode(req); err != nil {
		return nil, err
	}
	return protocol.ReadLine(c.reader)
}
