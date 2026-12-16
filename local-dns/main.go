package main

import (
	"log"
	"net"
	"os"
	"strings"

	"github.com/miekg/dns"
)

var records = map[string]string{
	"iu9.eric.ru.": "127.0.0.1",
	"iu9.peterson.ru.":   "127.0.0.2",
	"iu9.bmstu.ru.":   "127.0.0.3",
}

func handleDNS(w dns.ResponseWriter, r *dns.Msg) {
	msg := new(dns.Msg)
	msg.SetReply(r)

	switch {
	case r.Opcode != dns.OpcodeQuery:
		msg.Rcode = dns.RcodeNotImplemented
	case len(r.Question) != 1:
		msg.Rcode = dns.RcodeFormatError
	default:
		q := r.Question[0]
		log.Printf("DNS request: %s type=%d", q.Name, q.Qtype)
		ip, exists := records[strings.ToLower(q.Name)]
		switch {
		case q.Qclass != dns.ClassINET:
			msg.Rcode = dns.RcodeRefused
		case !exists:
			msg.Rcode = dns.RcodeNameError
		case q.Qtype == dns.TypeA:
			msg.Answer = append(msg.Answer, &dns.A{
				Hdr: dns.RR_Header{Name: q.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
				A:   net.ParseIP(ip).To4(),
			})
		}
	}

	if err := w.WriteMsg(msg); err != nil {
		log.Printf("DNS response error: %v", err)
	}
}

func main() {
	addr := os.Getenv("DNS_ADDR")
	if addr == "" {
		addr = ":53"
	}
	mux := dns.NewServeMux()
	mux.HandleFunc(".", handleDNS)
	server := &dns.Server{
		Addr:    addr,
		Net:     "udp",
		Handler: mux,
		NotifyStartedFunc: func() {
			log.Printf("My Local DNS Server started! Listening on UDP %s", addr)
		},
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
