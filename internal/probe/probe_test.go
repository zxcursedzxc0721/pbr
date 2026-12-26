package probe

import (
	"bufio"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

type socksRequest struct {
	cmd      byte
	atyp     byte
	host     string
	port     int
	usedAuth bool
}

type fakeSOCKS struct {
	t            *testing.T
	ln           net.Listener
	requireAuth  bool
	user, pass   string
	udpAssociate bool
	rep          byte

	mu       sync.Mutex
	requests []socksRequest
}

func startFakeSOCKS(t *testing.T, s *fakeSOCKS) *fakeSOCKS {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	s.t = t
	s.ln = ln
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.handle(c)
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return s
}

func (s *fakeSOCKS) addr() string { return s.ln.Addr().String() }

func (s *fakeSOCKS) recorded() []socksRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]socksRequest, len(s.requests))
	copy(out, s.requests)
	return out
}

func (s *fakeSOCKS) handle(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	br := bufio.NewReader(conn)

	head := make([]byte, 2)
	if _, err := io.ReadFull(br, head); err != nil || head[0] != 0x05 {
		return
	}
	methods := make([]byte, int(head[1]))
	if _, err := io.ReadFull(br, methods); err != nil {
		return
	}
	has := func(m byte) bool {
		for _, x := range methods {
			if x == m {
				return true
			}
		}
		return false
	}
	var method byte
	if s.requireAuth {
		if has(0x02) {
			method = 0x02
		} else {
			method = 0xFF
		}
	} else {
		if has(0x00) {
			method = 0x00
		} else {
			method = 0xFF
		}
	}
	if _, err := conn.Write([]byte{0x05, method}); err != nil || method == 0xFF {
		return
	}
	usedAuth := false
	if method == 0x02 {
		ah := make([]byte, 2)
		if _, err := io.ReadFull(br, ah); err != nil || ah[0] != 0x01 {
			return
		}
		u := make([]byte, int(ah[1]))
		if _, err := io.ReadFull(br, u); err != nil {
			return
		}
		pl := make([]byte, 1)
		if _, err := io.ReadFull(br, pl); err != nil {
			return
		}
		p := make([]byte, int(pl[0]))
		if _, err := io.ReadFull(br, p); err != nil {
			return
		}
		if string(u) != s.user || string(p) != s.pass {
			_, _ = conn.Write([]byte{0x01, 0x01})
			return
		}
		_, _ = conn.Write([]byte{0x01, 0x00})
		usedAuth = true
	}

	req := make([]byte, 4)
	if _, err := io.ReadFull(br, req); err != nil || req[0] != 0x05 {
		return
	}
	rec := socksRequest{cmd: req[1], atyp: req[3], usedAuth: usedAuth}
	switch req[3] {
	case 0x01:
		ip := make([]byte, 4)
		if _, err := io.ReadFull(br, ip); err != nil {
			return
		}
		rec.host = net.IP(ip).String()
	case 0x04:
		ip := make([]byte, 16)
		if _, err := io.ReadFull(br, ip); err != nil {
			return
		}
		rec.host = net.IP(ip).String()
	case 0x03:
		l := make([]byte, 1)
		if _, err := io.ReadFull(br, l); err != nil {
			return
		}
		h := make([]byte, int(l[0]))
		if _, err := io.ReadFull(br, h); err != nil {
			return
		}
		rec.host = string(h)
	default:
		return
	}
	pb := make([]byte, 2)
	if _, err := io.ReadFull(br, pb); err != nil {
		return
	}
	rec.port = int(binary.BigEndian.Uint16(pb))
	s.mu.Lock()
	s.requests = append(s.requests, rec)
	s.mu.Unlock()

	rep := s.rep
	if req[1] == 0x03 {
		if s.udpAssociate {
			rep = 0
		} else if s.rep == 0 {
			rep = 0x07 // command not supported
		}
	}
	// Reply: VER REP RSV ATYP=IPv4 127.0.0.1:0
	_, _ = conn.Write([]byte{0x05, rep, 0x00, 0x01, 127, 0, 0, 1, 0, 0})
	// Keep the connection open briefly so the client reads the reply.
	if req[1] == 0x01 && rep == 0 {
		_, _ = br.ReadByte()
	}
}

func TestSocks5RemoteDNS(t *testing.T) {
	s := startFakeSOCKS(t, &fakeSOCKS{udpAssociate: true})
	res := Check("socks5", s.addr(), nil, true, "example.com:443", 3*time.Second)
	if !res.OK() {
		t.Fatalf("Check failed: %v", res.Err)
	}
	if res.TCPMs < 0 || res.TunnelMs < 0 {
		t.Fatalf("negative timings: %+v", res)
	}
	if res.UDPSupport == nil || !*res.UDPSupport {
		t.Fatalf("UDPSupport = %v, want true", res.UDPSupport)
	}
	reqs := s.recorded()
	if len(reqs) < 2 {
		t.Fatalf("requests = %+v, want CONNECT and UDP ASSOCIATE", reqs)
	}
	if reqs[0].cmd != 0x01 || reqs[0].atyp != 0x03 || reqs[0].host != "example.com" || reqs[0].port != 443 {
		t.Fatalf("CONNECT request = %+v", reqs[0])
	}
	if reqs[1].cmd != 0x03 {
		t.Fatalf("second request = %+v, want UDP ASSOCIATE", reqs[1])
	}
}

func TestSocks5LocalDNS(t *testing.T) {
	s := startFakeSOCKS(t, &fakeSOCKS{udpAssociate: true})
	res := Check("socks5", s.addr(), nil, false, "192.0.2.10:8443", 3*time.Second)
	if !res.OK() {
		t.Fatalf("Check failed: %v", res.Err)
	}
	reqs := s.recorded()
	if reqs[0].atyp != 0x01 || reqs[0].host != "192.0.2.10" || reqs[0].port != 8443 {
		t.Fatalf("CONNECT request = %+v", reqs[0])
	}
}

func TestSocks5IPv6Target(t *testing.T) {
	s := startFakeSOCKS(t, &fakeSOCKS{udpAssociate: true})
	res := Check("socks5", s.addr(), nil, true, "[2001:db8::1]:443", 3*time.Second)
	if !res.OK() {
		t.Fatalf("Check failed: %v", res.Err)
	}
	reqs := s.recorded()
	if reqs[0].atyp != 0x04 || reqs[0].host != "2001:db8::1" || reqs[0].port != 443 {
		t.Fatalf("CONNECT request = %+v", reqs[0])
	}
}

func TestSocks5Auth(t *testing.T) {
	s := startFakeSOCKS(t, &fakeSOCKS{requireAuth: true, user: "user", pass: "p@ss", udpAssociate: true})
	res := Check("socks5", s.addr(), &Auth{Username: "user", Password: "p@ss"}, true, "example.com:443", 3*time.Second)
	if !res.OK() {
		t.Fatalf("Check with valid auth failed: %v", res.Err)
	}
	reqs := s.recorded()
	if len(reqs) == 0 || !reqs[0].usedAuth {
		t.Fatalf("auth was not used: %+v", reqs)
	}

	res = Check("socks5", s.addr(), &Auth{Username: "user", Password: "wrong"}, true, "example.com:443", 3*time.Second)
	if res.OK() || res.Err == nil || !strings.Contains(res.Err.Error(), "invalid username or password") {
		t.Fatalf("wrong password result: %+v", res)
	}

	res = Check("socks5", s.addr(), nil, true, "example.com:443", 3*time.Second)
	if res.OK() || res.Err == nil || !strings.Contains(res.Err.Error(), "requires a username and password") {
		t.Fatalf("missing auth result: %+v", res)
	}
}

func TestSocks5ReplyErrors(t *testing.T) {
	cases := map[byte]string{
		1: "general proxy error",
		2: "connection not allowed by proxy rules",
		3: "network unreachable",
		4: "host unreachable",
		5: "connection refused",
		6: "TTL",
		7: "command not supported",
		8: "address type not supported",
	}
	for rep, want := range cases {
		t.Run(fmt.Sprintf("rep%d", rep), func(t *testing.T) {
			s := startFakeSOCKS(t, &fakeSOCKS{rep: rep, udpAssociate: true})
			res := Check("socks5", s.addr(), nil, true, "example.com:443", 3*time.Second)
			if res.OK() || res.Err == nil {
				t.Fatalf("expected error for REP=%d", rep)
			}
			if !strings.Contains(res.Err.Error(), want) || !strings.Contains(res.Err.Error(), fmt.Sprintf("code %d", rep)) {
				t.Fatalf("error = %q, want %q and code %d", res.Err.Error(), want, rep)
			}
		})
	}
}

func TestSocks5UDPUnsupported(t *testing.T) {
	s := startFakeSOCKS(t, &fakeSOCKS{udpAssociate: false})
	res := Check("socks5", s.addr(), nil, true, "example.com:443", 3*time.Second)
	if !res.OK() {
		t.Fatalf("TCP tunnel should succeed without UDP: %v", res.Err)
	}
	if res.UDPSupport == nil || *res.UDPSupport {
		t.Fatalf("UDPSupport = %v, want false", res.UDPSupport)
	}
}

func TestSocks5NotAProxy(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		buf := make([]byte, 16)
		_, _ = c.Read(buf)
		_, _ = c.Write([]byte("HTTP/1.1 400 Bad Request\r\n\r\n"))
	}()
	res := Check("socks5", ln.Addr().String(), nil, true, "example.com:443", 2*time.Second)
	if res.OK() || res.Err == nil || !strings.Contains(res.Err.Error(), "SOCKS5") {
		t.Fatalf("result = %+v", res)
	}
}

type httpRequest struct {
	line string
	auth string
}

type fakeHTTP struct {
	ln          net.Listener
	requireAuth bool
	user, pass  string
	forceStatus string // e.g. "403 Forbidden"

	mu       sync.Mutex
	requests []httpRequest
}

func startFakeHTTP(t *testing.T, s *fakeHTTP) *fakeHTTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	s.ln = ln
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.handle(c)
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return s
}

func (s *fakeHTTP) addr() string { return s.ln.Addr().String() }

func (s *fakeHTTP) recorded() []httpRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]httpRequest, len(s.requests))
	copy(out, s.requests)
	return out
}

func (s *fakeHTTP) handle(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	br := bufio.NewReader(conn)
	var lines []string
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		lines = append(lines, line)
		if len(lines) > 50 {
			return
		}
	}
	if len(lines) == 0 {
		return
	}
	req := httpRequest{line: lines[0]}
	for _, l := range lines[1:] {
		if strings.HasPrefix(strings.ToLower(l), "proxy-authorization:") {
			req.auth = strings.TrimSpace(l[len("proxy-authorization:"):])
		}
	}
	s.mu.Lock()
	s.requests = append(s.requests, req)
	s.mu.Unlock()

	expected := "Basic " + base64.StdEncoding.EncodeToString([]byte(s.user+":"+s.pass))
	switch {
	case s.forceStatus != "":
		_, _ = io.WriteString(conn, "HTTP/1.1 "+s.forceStatus+"\r\nContent-Length: 0\r\n\r\n")
	case s.requireAuth && req.auth != expected:
		_, _ = io.WriteString(conn, "HTTP/1.1 407 Proxy Authentication Required\r\nProxy-Authenticate: Basic realm=\"test\"\r\nContent-Length: 0\r\n\r\n")
	default:
		_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection established\r\n\r\n")
	}
}

func TestHTTPRemoteDNS(t *testing.T) {
	s := startFakeHTTP(t, &fakeHTTP{})
	res := Check("http", s.addr(), nil, true, "example.com:443", 3*time.Second)
	if !res.OK() {
		t.Fatalf("Check failed: %v", res.Err)
	}
	if res.UDPSupport != nil {
		t.Fatalf("HTTP probe must not report UDP support: %v", *res.UDPSupport)
	}
	reqs := s.recorded()
	if len(reqs) != 1 || reqs[0].line != "CONNECT example.com:443 HTTP/1.1" {
		t.Fatalf("requests = %+v", reqs)
	}
	if reqs[0].auth != "" {
		t.Fatalf("unexpected auth header: %q", reqs[0].auth)
	}
}

func TestHTTPAuth(t *testing.T) {
	s := startFakeHTTP(t, &fakeHTTP{requireAuth: true, user: "bob", pass: "secret"})
	res := Check("http", s.addr(), &Auth{Username: "bob", Password: "secret"}, true, "example.com:443", 3*time.Second)
	if !res.OK() {
		t.Fatalf("valid auth failed: %v", res.Err)
	}
	if got := s.recorded()[0].auth; got != "Basic "+base64.StdEncoding.EncodeToString([]byte("bob:secret")) {
		t.Fatalf("auth header = %q", got)
	}

	res = Check("http", s.addr(), &Auth{Username: "bob", Password: "wrong"}, true, "example.com:443", 3*time.Second)
	if res.OK() || res.Err == nil || !strings.Contains(res.Err.Error(), "407") {
		t.Fatalf("wrong auth result: %+v", res)
	}
	res = Check("http", s.addr(), nil, true, "example.com:443", 3*time.Second)
	if res.OK() || res.Err == nil || !strings.Contains(res.Err.Error(), "are configured") {
		t.Fatalf("missing auth result: %+v", res)
	}
}

func TestHTTPRejected(t *testing.T) {
	s := startFakeHTTP(t, &fakeHTTP{forceStatus: "403 Forbidden"})
	res := Check("http", s.addr(), nil, true, "example.com:443", 3*time.Second)
	if res.OK() || res.Err == nil || !strings.Contains(res.Err.Error(), "rejected CONNECT") || !strings.Contains(res.Err.Error(), "403") {
		t.Fatalf("result = %+v", res)
	}
}

func TestHTTPLocalDNS(t *testing.T) {
	s := startFakeHTTP(t, &fakeHTTP{})
	res := Check("http", s.addr(), nil, false, "localhost:8080", 3*time.Second)
	if !res.OK() {
		t.Fatalf("Check failed: %v", res.Err)
	}
	// localhost resolves to 127.0.0.1 (or ::1); the CONNECT line must contain an IP.
	line := s.recorded()[0].line
	if !strings.HasPrefix(line, "CONNECT 127.0.0.1:8080 ") && !strings.HasPrefix(line, "CONNECT [::1]:8080 ") {
		t.Fatalf("CONNECT line = %q, expected locally resolved IP", line)
	}
}

func TestHTTPNotAProxy(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		buf := make([]byte, 512)
		_, _ = c.Read(buf)
		_, _ = c.Write([]byte{0x05, 0x00, 0x01, 0x02, 0x03})
	}()
	res := Check("http", ln.Addr().String(), nil, true, "example.com:443", 2*time.Second)
	if res.OK() || res.Err == nil || !strings.Contains(res.Err.Error(), "not look like an HTTP proxy") {
		t.Fatalf("result = %+v", res)
	}
}

func TestDialFailure(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	res := Check("socks5", addr, nil, true, "example.com:443", 2*time.Second)
	if res.OK() || res.Err == nil || !strings.Contains(res.Err.Error(), "failed to connect to proxy") {
		t.Fatalf("result = %+v", res)
	}
}

func TestInvalidArguments(t *testing.T) {
	res := Check("socks5", "127.0.0.1:1", nil, true, "nohostport", time.Second)
	if res.OK() || res.Err == nil || !strings.Contains(res.Err.Error(), "invalid target address") {
		t.Fatalf("bad target result = %+v", res)
	}
	res = Check("socks5", "127.0.0.1:1", nil, true, "example.com:0", time.Second)
	if res.OK() || res.Err == nil || !strings.Contains(res.Err.Error(), "port") {
		t.Fatalf("bad port result = %+v", res)
	}
	res = Check("ftp", "127.0.0.1:1", nil, true, "example.com:443", time.Second)
	if res.OK() || res.Err == nil || !strings.Contains(res.Err.Error(), "unknown probe protocol") {
		t.Fatalf("bad protocol result = %+v", res)
	}
}
