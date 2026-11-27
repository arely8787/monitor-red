package monitoring

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"sync"
	"syscall"
	"time"

	"monitor-red/backend/internal/devices"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

type Result struct {
	Method  string `json:"method"`
	OK      bool   `json:"ok"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Prober struct {
	policy  *Policy
	cipher  *devices.CredentialCipher
	timeout time.Duration
	slots   chan struct{}
	mu      sync.Mutex
	active  map[int64]bool
}

func NewProber(policy *Policy, cipher *devices.CredentialCipher, timeout time.Duration) *Prober {
	return &Prober{policy: policy, cipher: cipher, timeout: timeout, slots: make(chan struct{}, 4), active: make(map[int64]bool)}
}

func (p *Prober) Test(ctx context.Context, target devices.ProbeTarget) Result {
	method := target.Method
	result := Result{Method: method}
	set := func(code, message string) Result {
		result.OK, result.Code, result.Message = code == "ok", code, message
		return result
	}
	if method != "ping" && method != "restconf" {
		return set("unsupported", "la prueba de este método aún no está disponible")
	}
	select {
	case p.slots <- struct{}{}:
		defer func() { <-p.slots }()
	default:
		return set("busy", "demasiadas pruebas de conectividad en curso")
	}
	if target.DeviceID > 0 {
		p.mu.Lock()
		if p.active[target.DeviceID] {
			p.mu.Unlock()
			return set("busy", "ya existe una prueba en curso para este dispositivo")
		}
		p.active[target.DeviceID] = true
		p.mu.Unlock()
		defer func() {
			p.mu.Lock()
			delete(p.active, target.DeviceID)
			p.mu.Unlock()
		}()
	}

	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	if method == "restconf" && !p.policy.ports[target.RESTCONF.Port] {
		return set("destination_denied", "puerto RESTCONF fuera de la política de monitoreo")
	}
	ip, err := p.policy.resolve(ctx, target.Host)
	if errors.Is(err, errDestination) {
		return set("destination_denied", "destino fuera de la política de monitoreo")
	}
	if err != nil {
		return set("resolution", "no se pudo verificar la resolución o la política de red del destino")
	}
	if method == "restconf" {
		settings := target.RESTCONF
		if settings.InsecureTLS {
			return set("tls", "desactiva el modo TLS inseguro para realizar la prueba")
		}
		var password string
		if settings.Username != "" || len(target.Ciphertext) > 0 {
			password, err = p.cipher.Decrypt(target.Host, settings, target.Ciphertext)
			if errors.Is(err, devices.ErrCredentialKey) {
				return set("configuration", "configura la clave de cifrado RESTCONF")
			}
			if err != nil {
				return set("credentials_required", "vuelve a configurar las credenciales RESTCONF")
			}
		}
		status, probeErr := testRESTCONF(ctx, target.Host, ip, settings.Port, settings.Username, password, nil, (&net.Dialer{}).DialContext)
		switch {
		case probeErr != nil:
			err = probeErr
		case status == http.StatusUnauthorized || status == http.StatusForbidden:
			return set("authentication", "el dispositivo rechazó la autenticación RESTCONF")
		case status < 200 || status >= 300:
			return set("restconf", "el servicio no confirmó la raíz RESTCONF")
		}
	} else {
		err = ping(ctx, ip)
	}
	if err == nil {
		return set("ok", "prueba de conectividad completada")
	}
	var networkError net.Error
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &networkError) && networkError.Timeout()) {
		return set("timeout", "la prueba superó el tiempo máximo")
	}
	var tlsError handshakeError
	if errors.As(err, &tlsError) {
		return set("tls", "no se pudo verificar o negociar TLS")
	}
	if method == "ping" && (errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.EPROTONOSUPPORT)) {
		return set("permission", "el entorno no permite sockets ICMP")
	}
	return set("unreachable", "no se pudo conectar con el dispositivo")
}

type handshakeError struct{ error }

func (e handshakeError) Unwrap() error { return e.error }

type dialContext func(context.Context, string, string) (net.Conn, error)

func testRESTCONF(ctx context.Context, host string, ip netip.Addr, port int, username, password string, tlsConfig *tls.Config, dial dialContext) (int, error) {
	if tlsConfig == nil {
		tlsConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	} else {
		tlsConfig = tlsConfig.Clone()
	}
	tlsConfig.ServerName = host
	portText := strconv.Itoa(port)
	transport := &http.Transport{
		DisableKeepAlives:      true,
		DisableCompression:     true,
		MaxResponseHeaderBytes: 32 << 10,
		DialTLSContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			conn, err := dial(ctx, network, net.JoinHostPort(ip.String(), portText))
			if err != nil {
				return nil, err
			}
			secure := tls.Client(conn, tlsConfig)
			if err := secure.HandshakeContext(ctx); err != nil {
				conn.Close()
				return nil, handshakeError{err}
			}
			return secure, nil
		},
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	endpoint := url.URL{Scheme: "https", Host: net.JoinHostPort(host, portText), Path: "/restconf"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/yang-data+json")
	if username != "" {
		req.SetBasicAuth(username, password)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

func ping(ctx context.Context, ip netip.Addr) error {
	network, bind, protocol := "udp4", "0.0.0.0", 1
	var echo, reply icmp.Type = ipv4.ICMPTypeEcho, ipv4.ICMPTypeEchoReply
	if ip.Is6() {
		network, bind, protocol = "udp6", "::", 58
		echo, reply = ipv6.ICMPTypeEchoRequest, ipv6.ICMPTypeEchoReply
	}
	conn, err := icmp.ListenPacket(network, bind)
	if err != nil {
		return err
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return err
		}
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	token := make([]byte, 16)
	if _, err := rand.Read(token); err != nil {
		return err
	}
	message := icmp.Message{Type: echo, Body: &icmp.Echo{Seq: 1, Data: token}}
	wire, err := message.Marshal(nil)
	if err != nil {
		return err
	}
	if _, err := conn.WriteTo(wire, &net.UDPAddr{IP: net.IP(ip.AsSlice())}); err != nil {
		return err
	}
	var buffer [256]byte
	for {
		n, peer, err := conn.ReadFrom(buffer[:])
		if err != nil {
			return err
		}
		source, ok := peer.(*net.UDPAddr)
		if !ok || !source.IP.Equal(net.IP(ip.AsSlice())) {
			continue
		}
		packet, err := icmp.ParseMessage(protocol, buffer[:n])
		if err != nil || packet.Type != reply {
			continue
		}
		if body, ok := packet.Body.(*icmp.Echo); ok && body.Seq == 1 && string(body.Data) == string(token) {
			return nil
		}
	}
}
