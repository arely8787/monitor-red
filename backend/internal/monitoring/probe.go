package monitoring

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"io"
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
	// Metrics solo se llena en Observe, para equipos RESTCONF disponibles.
	Metrics *Metrics `json:"-"`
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

// Test es la prueba de conectividad: solo confirma la disponibilidad.
func (p *Prober) Test(ctx context.Context, target devices.ProbeTarget) Result {
	return p.run(ctx, target, false)
}

// Observe es la sonda del colector: además mide CPU, memoria e interfaces de
// los equipos RESTCONF que responden.
func (p *Prober) Observe(ctx context.Context, target devices.ProbeTarget) Result {
	return p.run(ctx, target, true)
}

func (p *Prober) run(ctx context.Context, target devices.ProbeTarget, withMetrics bool) Result {
	parent := ctx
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
		session := newRESTCONFSession(target.Host, ip, settings.Port, settings.Username, password, nil, (&net.Dialer{}).DialContext)
		status, _, probeErr := session.get(ctx, "/restconf", 0)
		switch {
		case probeErr != nil:
			err = probeErr
		case status == http.StatusUnauthorized || status == http.StatusForbidden:
			return set("authentication", "el dispositivo rechazó la autenticación RESTCONF")
		case status < 200 || status >= 300:
			return set("restconf", "el servicio no confirmó la raíz RESTCONF")
		}
		if probeErr == nil && withMetrics {
			// Cada modelo tiene su propio plazo: la disponibilidad ya se confirmó.
			result.Metrics = session.metrics(parent, p.timeout)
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

// restconfSession hace peticiones GET a un equipo con TLS verificado, contra la
// IP ya validada por la política de destinos.
type restconfSession struct {
	client             *http.Client
	host               string
	port               int
	username, password string
}

func newRESTCONFSession(host string, ip netip.Addr, port int, username, password string, tlsConfig *tls.Config, dial dialContext) *restconfSession {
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
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &restconfSession{client: client, host: host, port: port, username: username, password: password}
}

var errBodyTooLarge = errors.New("respuesta RESTCONF demasiado grande")

// get devuelve el estado HTTP y, si limit > 0, hasta limit bytes del cuerpo.
func (s *restconfSession) get(ctx context.Context, path string, limit int64) (int, []byte, error) {
	endpoint := url.URL{Scheme: "https", Host: net.JoinHostPort(s.host, strconv.Itoa(s.port)), Path: path}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/yang-data+json")
	if s.username != "" {
		req.SetBasicAuth(s.username, s.password)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	if limit <= 0 {
		return resp.StatusCode, nil, nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if int64(len(body)) > limit {
		return resp.StatusCode, nil, errBodyTooLarge
	}
	return resp.StatusCode, body, nil
}

// metrics consulta cada modelo por separado. Un modelo que falla (HTTP no 2xx,
// tiempo agotado, cuerpo excesivo o formato inválido) deja solo su campo en nil.
func (s *restconfSession) metrics(ctx context.Context, timeout time.Duration) *Metrics {
	fetch := func(path string) []byte {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		status, body, err := s.get(ctx, path, maxMetricsBody)
		if err != nil || status < 200 || status >= 300 {
			return nil
		}
		return body
	}
	metrics := &Metrics{}
	if body := fetch(restconfCPUPath); body != nil {
		metrics.CPU = parseCPU(body)
	}
	if body := fetch(restconfMemoryPath); body != nil {
		metrics.Memory = parseMemory(body)
	}
	if body := fetch(restconfInterfacesPath); body != nil {
		metrics.Interfaces = parseInterfaces(body)
	}
	return metrics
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
