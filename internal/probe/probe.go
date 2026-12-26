// Package probe checks that a SOCKS5 or HTTP CONNECT proxy is actually usable.
// It is pure Go and does not require admin rights or WinDivert.
package probe

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

// Auth holds optional proxy credentials.
type Auth struct {
	Username string
	Password string
}

// Result describes the outcome of a proxy probe.
type Result struct {
	Protocol   string // "socks5" or "http"
	ProxyAddr  string
	Target     string
	TCPMs      int64 // dial time to the proxy port
	TunnelMs   int64 // total time from start until the tunnel is established
	UDPSupport *bool // SOCKS5 only: whether UDP ASSOCIATE succeeded
	Err        error
}

// OK reports whether the TCP tunnel was established.
func (r Result) OK() bool { return r.Err == nil }

// Check connects to proxyAddr, performs the protocol handshake and opens a
// CONNECT tunnel to target ("host:port"). remoteDNS=true sends the target
// hostname to the proxy (socks5h semantics / HTTP CONNECT domain) instead of
// resolving it locally. For SOCKS5 it additionally probes UDP ASSOCIATE.
func Check(protocol, proxyAddr string, auth *Auth, remoteDNS bool, target string, timeout time.Duration) Result {
	start := time.Now()
	res := Result{Protocol: protocol, ProxyAddr: proxyAddr, Target: target}
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if protocol != "socks5" && protocol != "http" {
		res.Err = fmt.Errorf("unknown probe protocol %q", protocol)
		return res
	}
	host, portStr, err := net.SplitHostPort(target)
	if err != nil || host == "" {
		res.Err = fmt.Errorf("invalid target address %q (expected host:port)", target)
		return res
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		res.Err = fmt.Errorf("invalid port in target address %q", target)
		return res
	}

	deadline := start.Add(timeout)
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.Dial("tcp", proxyAddr)
	if err != nil {
		res.Err = fmt.Errorf("failed to connect to proxy %s: %v", proxyAddr, err)
		return res
	}
	res.TCPMs = time.Since(start).Milliseconds()
	if err := conn.SetDeadline(deadline); err != nil {
		_ = conn.Close()
		res.Err = err
		return res
	}

	if protocol == "socks5" {
		err = socksTunnel(conn, host, port, auth, remoteDNS)
	} else {
		err = httpTunnel(conn, host, port, auth, remoteDNS, deadline)
	}
	_ = conn.Close()
	if err != nil {
		res.Err = err
		return res
	}
	res.TunnelMs = time.Since(start).Milliseconds()

	if protocol == "socks5" {
		udpOK := socksUDPAssociate(proxyAddr, auth, deadline)
		res.UDPSupport = &udpOK
	}
	return res
}

// ---------------------------------------------------------------------------
// SOCKS5 (RFC 1928 / RFC 1929)

func socksTunnel(conn net.Conn, host string, port int, auth *Auth, remoteDNS bool) error {
	if err := socksHandshake(conn, auth); err != nil {
		return err
	}
	addr, err := socksTarget(host, remoteDNS)
	if err != nil {
		return err
	}
	req := make([]byte, 0, 32)
	req = append(req, 0x05, 0x01, 0x00) // VER, CONNECT, RSV
	req = append(req, encodeSocksAddr(addr, port)...)
	if _, err := conn.Write(req); err != nil {
		return fmt.Errorf("SOCKS5: failed to send CONNECT request: %v", err)
	}
	rep, err := readSocksReply(conn)
	if err != nil {
		return err
	}
	if rep != 0 {
		return fmt.Errorf("SOCKS5 CONNECT to %s rejected (code %d): %s", host, rep, socksReplyText(rep))
	}
	return nil
}

type socksAddr struct {
	atyp byte
	host string
	ip   net.IP
}

func encodeSocksAddr(a socksAddr, port int) []byte {
	var out []byte
	out = append(out, a.atyp)
	if a.atyp == 0x03 {
		out = append(out, byte(len(a.host)))
		out = append(out, a.host...)
	} else {
		out = append(out, a.ip...)
	}
	out = binary.BigEndian.AppendUint16(out, uint16(port))
	return out
}

// socksTarget decides whether to use ATYP DOMAIN (remote DNS) or a literal IP.
func socksTarget(host string, remoteDNS bool) (socksAddr, error) {
	if ip := net.ParseIP(host); ip != nil {
		if v4 := ip.To4(); v4 != nil {
			return socksAddr{atyp: 0x01, ip: v4}, nil
		}
		return socksAddr{atyp: 0x04, ip: ip.To16()}, nil
	}
	if remoteDNS {
		if len(host) > 255 {
			return socksAddr{}, fmt.Errorf("SOCKS5: hostname %q is longer than 255 bytes", host)
		}
		return socksAddr{atyp: 0x03, host: host}, nil
	}
	ips, err := resolveHost(host, 15*time.Second)
	if err != nil {
		return socksAddr{}, fmt.Errorf("failed to resolve hostname %q locally: %v", host, err)
	}
	ip := ips[0]
	if v4 := ip.To4(); v4 != nil {
		return socksAddr{atyp: 0x01, ip: v4}, nil
	}
	return socksAddr{atyp: 0x04, ip: ip.To16()}, nil
}

// resolveHost resolves a hostname locally, preferring IPv4.
func resolveHost(host string, timeout time.Duration) ([]net.IP, error) {
	if ip := net.ParseIP(host); ip != nil {
		return []net.IP{ip}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(addrs) == 0 {
		return nil, fmt.Errorf("no addresses")
	}
	var v4, v6 []net.IP
	for _, a := range addrs {
		if ip4 := a.IP.To4(); ip4 != nil {
			v4 = append(v4, ip4)
		} else {
			v6 = append(v6, a.IP)
		}
	}
	if len(v4) > 0 {
		return v4, nil
	}
	return v6, nil
}

// socksHandshake performs the method negotiation and optional RFC 1929 auth.
func socksHandshake(conn net.Conn, auth *Auth) error {
	useAuth := auth != nil && auth.Username != ""
	greeting := []byte{0x05, 0x02, 0x00, 0x02}
	if !useAuth {
		greeting = []byte{0x05, 0x01, 0x00}
	}
	if _, err := conn.Write(greeting); err != nil {
		return fmt.Errorf("SOCKS5: failed to send greeting: %v", err)
	}
	reply := make([]byte, 2)
	if _, err := io.ReadFull(conn, reply); err != nil {
		return fmt.Errorf("SOCKS5: proxy did not reply to greeting (it may not be a SOCKS5 proxy): %v", err)
	}
	if reply[0] != 0x05 {
		return fmt.Errorf("SOCKS5: invalid version in reply (0x%02X) - this does not look like a SOCKS5 proxy", reply[0])
	}
	switch reply[1] {
	case 0x00:
		return nil
	case 0x02:
		if !useAuth {
			return fmt.Errorf("SOCKS5: proxy requires a username and password, but none are configured")
		}
		if len(auth.Username) > 255 || len(auth.Password) > 255 {
			return fmt.Errorf("SOCKS5: username or password is longer than 255 bytes")
		}
		msg := make([]byte, 0, 3+len(auth.Username)+len(auth.Password))
		msg = append(msg, 0x01, byte(len(auth.Username)))
		msg = append(msg, auth.Username...)
		msg = append(msg, byte(len(auth.Password)))
		msg = append(msg, auth.Password...)
		if _, err := conn.Write(msg); err != nil {
			return fmt.Errorf("SOCKS5: failed to send username/password: %v", err)
		}
		ar := make([]byte, 2)
		if _, err := io.ReadFull(conn, ar); err != nil {
			return fmt.Errorf("SOCKS5: proxy did not reply to authentication: %v", err)
		}
		if ar[0] != 0x01 || ar[1] != 0x00 {
			return fmt.Errorf("SOCKS5: invalid username or password (status %d)", ar[1])
		}
		return nil
	case 0xFF:
		if !useAuth {
			return fmt.Errorf("SOCKS5: proxy rejected the offered authentication methods - it probably requires a username and password")
		}
		return fmt.Errorf("SOCKS5: proxy rejected the offered authentication methods (username/password did not match)")
	default:
		return fmt.Errorf("SOCKS5: proxy selected an unsupported authentication method 0x%02X", reply[1])
	}
}

// readSocksReply reads a reply to CONNECT (or any request) and returns REP.
func readSocksReply(conn net.Conn) (byte, error) {
	head := make([]byte, 4)
	if _, err := io.ReadFull(conn, head); err != nil {
		return 0, fmt.Errorf("SOCKS5: failed to read proxy reply: %v", err)
	}
	if head[0] != 0x05 {
		return 0, fmt.Errorf("SOCKS5: invalid version in reply (0x%02X)", head[0])
	}
	var skip int
	switch head[3] {
	case 0x01:
		skip = 4
	case 0x04:
		skip = 16
	case 0x03:
		lb := make([]byte, 1)
		if _, err := io.ReadFull(conn, lb); err != nil {
			return 0, fmt.Errorf("SOCKS5: truncated proxy reply: %v", err)
		}
		skip = int(lb[0])
	default:
		return 0, fmt.Errorf("SOCKS5: unknown address type in reply (0x%02X)", head[3])
	}
	rest := make([]byte, skip+2) // bound address + port
	if _, err := io.ReadFull(conn, rest); err != nil {
		return 0, fmt.Errorf("SOCKS5: truncated proxy reply: %v", err)
	}
	return head[1], nil
}

func socksReplyText(rep byte) string {
	switch rep {
	case 1:
		return "general proxy error"
	case 2:
		return "connection not allowed by proxy rules"
	case 3:
		return "network unreachable"
	case 4:
		return "host unreachable"
	case 5:
		return "connection refused"
	case 6:
		return "TTL expired"
	case 7:
		return "command not supported"
	case 8:
		return "address type not supported"
	default:
		return "unknown error"
	}
}

// socksUDPAssociate returns true if the proxy accepts UDP ASSOCIATE on a
// fresh connection.
func socksUDPAssociate(proxyAddr string, auth *Auth, deadline time.Time) bool {
	left := time.Until(deadline)
	if left <= 0 {
		return false
	}
	conn, err := net.DialTimeout("tcp", proxyAddr, left)
	if err != nil {
		return false
	}
	defer conn.Close()
	// Give the UDP probe its own short budget, bounded by the overall deadline.
	udpDeadline := time.Now().Add(3 * time.Second)
	if udpDeadline.After(deadline) {
		udpDeadline = deadline
	}
	if err := conn.SetDeadline(udpDeadline); err != nil {
		return false
	}
	if err := socksHandshake(conn, auth); err != nil {
		return false
	}
	req := []byte{0x05, 0x03, 0x00, 0x01, 0, 0, 0, 0, 0, 0} // UDP ASSOCIATE 0.0.0.0:0
	if _, err := conn.Write(req); err != nil {
		return false
	}
	rep, err := readSocksReply(conn)
	return err == nil && rep == 0
}

// ---------------------------------------------------------------------------
// HTTP CONNECT

func httpTunnel(conn net.Conn, host string, port int, auth *Auth, remoteDNS bool, deadline time.Time) error {
	connectHost := host
	if !remoteDNS && net.ParseIP(host) == nil {
		ips, err := resolveHost(host, time.Until(deadline))
		if err != nil {
			return fmt.Errorf("failed to resolve hostname %q locally: %v", host, err)
		}
		connectHost = ips[0].String()
	}
	authority := net.JoinHostPort(connectHost, strconv.Itoa(port))

	var b strings.Builder
	b.WriteString("CONNECT " + authority + " HTTP/1.1\r\n")
	b.WriteString("Host: " + authority + "\r\n")
	b.WriteString("Proxy-Connection: Keep-Alive\r\n")
	if auth != nil && auth.Username != "" {
		cred := base64.StdEncoding.EncodeToString([]byte(auth.Username + ":" + auth.Password))
		b.WriteString("Proxy-Authorization: Basic " + cred + "\r\n")
	}
	b.WriteString("\r\n")
	if _, err := io.WriteString(conn, b.String()); err != nil {
		return fmt.Errorf("HTTP proxy: failed to send CONNECT: %v", err)
	}

	br := bufio.NewReader(io.LimitReader(conn, 64*1024))
	line, err := br.ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		return fmt.Errorf("HTTP proxy: failed to read response: %v", err)
	}
	statusLine := strings.TrimSpace(line)
	fields := strings.Fields(statusLine)
	if len(fields) < 2 || !strings.HasPrefix(fields[0], "HTTP/") {
		return fmt.Errorf("HTTP proxy: invalid response %q - this does not look like an HTTP proxy", truncate(statusLine, 80))
	}
	status := fields[1]
	// Drain the remaining response headers.
	for i := 0; i < 100; i++ {
		h, err := br.ReadString('\n')
		if err != nil {
			return fmt.Errorf("HTTP proxy: truncated response headers: %v", err)
		}
		if h == "\r\n" || h == "\n" {
			break
		}
	}
	if status == "407" {
		if auth != nil && auth.Username != "" {
			return fmt.Errorf("HTTP proxy requires authentication (407): check the username and password")
		}
		return fmt.Errorf("HTTP proxy requires authentication (407), but no username and password are configured")
	}
	if len(status) != 3 || status[0] != '2' {
		return fmt.Errorf("HTTP proxy rejected CONNECT: %s", truncate(statusLine, 120))
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
