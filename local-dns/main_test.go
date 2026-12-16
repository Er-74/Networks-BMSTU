package main

import (
	"net"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func TestDNS(t *testing.T) {
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	done := make(chan error, 1)
	server := &dns.Server{
		PacketConn:        conn,
		Handler:           dns.HandlerFunc(handleDNS),
		NotifyStartedFunc: func() { close(started) },
	}
	go func() { done <- server.ActivateAndServe() }()
	select {
	case <-started:
	case err := <-done:
		conn.Close()
		t.Fatalf("server did not start: %v", err)
	case <-time.After(3 * time.Second):
		conn.Close()
		t.Fatal("server startup timeout")
	}
	t.Cleanup(func() {
		if err := server.Shutdown(); err != nil {
			t.Error(err)
		}
		if err := <-done; err != nil {
			t.Error(err)
		}
	})

	cases := []struct {
		name  string
		qtype uint16
		rcode int
		ip    string
	}{
		{"iu9.eric.ru.", dns.TypeA, dns.RcodeSuccess, "127.0.0.1"},
		{"iu9.peterson.ru.", dns.TypeA, dns.RcodeSuccess, "127.0.0.2"},
		{"iu9.bmstu.ru.", dns.TypeA, dns.RcodeSuccess, "127.0.0.3"},
		{"IU9.ERIC.RU.", dns.TypeA, dns.RcodeSuccess, "127.0.0.1"},
		{"rndm.example.", dns.TypeA, dns.RcodeNameError, ""},
		{"iu9.eric.ru.", dns.TypeAAAA, dns.RcodeSuccess, ""},
	}
	client := &dns.Client{Net: "udp", Timeout: 2 * time.Second}
	for _, tc := range cases {
		t.Run(tc.name+"/"+dns.TypeToString[tc.qtype], func(t *testing.T) {
			query := new(dns.Msg)
			query.SetQuestion(tc.name, tc.qtype)
			response, _, err := client.Exchange(query, conn.LocalAddr().String())
			if err != nil {
				t.Fatal(err)
			}
			if response.Id != query.Id || !response.Response || response.RecursionAvailable || response.Rcode != tc.rcode {
				t.Fatalf("unexpected response: %v", response)
			}
			if tc.ip == "" {
				if len(response.Answer) != 0 {
					t.Fatalf("unexpected answers: %v", response.Answer)
				}
				return
			}
			if len(response.Answer) != 1 {
				t.Fatalf("expected one answer: %v", response.Answer)
			}
			a, ok := response.Answer[0].(*dns.A)
			if !ok || a.A.String() != tc.ip || a.Hdr.Ttl != 60 {
				t.Fatalf("unexpected A record: %v", response.Answer[0])
			}
		})
	}
}
