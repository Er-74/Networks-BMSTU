package main

import (
 "bytes"
 "crypto/rand"
 "crypto/tls"
 _ "embed"
 "encoding/base64"
 "flag"
 "fmt"
 "log"
 "mime"
 "net"
 "net/mail"
 "net/smtp"
 "os"
 "strings"
 "time"
)

//go:embed letter.html
var defaultBody string

const host = "smtp.yandex.ru"

func address(s string) (string, error) {
 if strings.ContainsAny(s, "\r\n") { return "", fmt.Errorf("перенос строки в адресе") }
 a, err := mail.ParseAddress(s)
 if err != nil { return "", err }
 return a.Address, nil
}

func message(from, to, subject, body string) []byte {
 var b bytes.Buffer
 id := make([]byte, 16)
 _, _ = rand.Read(id)
 fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\n", (&mail.Address{Address:from}).String(), (&mail.Address{Address:to}).String(), mime.BEncoding.Encode("UTF-8", subject))
 fmt.Fprintf(&b, "Date: %s\r\nMessage-ID: <%x@%s>\r\n", time.Now().Format(time.RFC1123Z), id, strings.SplitN(from, "@", 2)[1])
 b.WriteString("MIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n")
 encoded := base64.StdEncoding.EncodeToString([]byte(body))
 for len(encoded)>76 { b.WriteString(encoded[:76]+"\r\n"); encoded=encoded[76:] }
 b.WriteString(encoded+"\r\n")
 return b.Bytes()
}

func send(from, password, to string, msg []byte) error {
 conn, err := tls.DialWithDialer(&net.Dialer{Timeout:15*time.Second}, "tcp", host+":465", &tls.Config{ServerName:host, MinVersion:tls.VersionTLS12})
 if err != nil { return fmt.Errorf("соединение: %w",err) }
 defer conn.Close()
 if err = conn.SetDeadline(time.Now().Add(60*time.Second)); err != nil { return err }
 c, err := smtp.NewClient(conn, host)
 if err != nil { return err }
 defer c.Close()
 if err=c.Auth(smtp.PlainAuth("",from,password,host)); err != nil { return fmt.Errorf("авторизация (проверьте пароль приложения): %w",err) }
 if err=c.Mail(from); err != nil { return err }
 if err=c.Rcpt(to); err != nil { return err }
 w, err := c.Data()
 if err != nil { return err }
 if _,err=w.Write(msg); err != nil { return err }
 if err=w.Close(); err != nil { return err }
 // Письмо уже принято: ошибка QUIT не должна провоцировать повторную отправку.
 _ = c.Quit()
 return nil
}

func run() error {
 subject := flag.String("subject", "Случай на уроке истории", "Тема письма")
 bodyFile := flag.String("html", "", "Путь к HTML-файлу (по умолчанию встроенное письмо)")
 preview := flag.String("preview", "", "Сохранить .eml без отправки и без пароля")
 flag.Usage = func(){fmt.Fprintln(os.Stderr,"Использование: go run . [флаги] получатель@example.com");flag.PrintDefaults()}
 flag.Parse()
 if flag.NArg()!=1 { flag.Usage(); return fmt.Errorf("укажите один адрес получателя") }
 from,err:=address(os.Getenv("YANDEX_EMAIL"))
 if err!=nil {return fmt.Errorf("задайте корректный YANDEX_EMAIL: %w",err)}
 to,err:=address(flag.Arg(0)); if err!=nil {return fmt.Errorf("неверный получатель: %w",err)}
 if strings.ContainsAny(*subject,"\r\n") {return fmt.Errorf("тема должна быть одной строкой")}
 body:=defaultBody
 if *bodyFile!="" {data,err:=os.ReadFile(*bodyFile);if err!=nil{return err};body=string(data)}
 msg:=message(from,to,*subject,body)
 if *preview!="" {if err:=os.WriteFile(*preview,msg,0600);err!=nil{return err};fmt.Println("Письмо сохранено без отправки:",*preview);return nil}
 password:=os.Getenv("YANDEX_APP_PASSWORD")
 if password=="" {return fmt.Errorf("задайте YANDEX_APP_PASSWORD — пароль приложения Яндекса")}
 if err:=send(from,password,to,msg);err!=nil{return err}
 fmt.Println("Сервер принял письмо для",to)
 return nil
}

func main(){log.SetFlags(0);if err:=run();err!=nil{log.Fatal(err)}}
