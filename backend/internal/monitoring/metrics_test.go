package monitoring

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// Respuestas reales del CSR1000v (IOS-XE 16.08.01a) del 4 de diciembre de 2026.
func TestParseCSR1000vResponses(t *testing.T) {
	cpu := parseCPU(fixture(t, "csr1000v-cpu.json"))
	if cpu == nil || *cpu != 1 {
		t.Fatalf("cpu = %v", cpu)
	}

	memory := parseMemory(fixture(t, "csr1000v-memoria.json"))
	if memory == nil {
		t.Fatal("memoria nil")
	}
	// Solo el pool Processor: 353726496 / 1249870192 = 28.30 %.
	if memory.Percent != 28.3 || memory.TotalBytes != 1249870192 || memory.UsedBytes != 353726496 {
		t.Fatalf("memoria = %+v", memory)
	}
	if len(memory.Pools) != 2 || memory.Pools[1] != (MemoryPool{Name: "lsmpi_io", TotalBytes: 3149400, UsedBytes: 3148576, FreeBytes: 824}) {
		t.Fatalf("pools = %+v", memory.Pools)
	}

	interfaces := parseInterfaces(fixture(t, "csr1000v-interfaces.json"))
	if len(interfaces) != 4 {
		t.Fatalf("se esperaban 4 interfaces físicas (sin Control Plane): %+v", interfaces)
	}
	for i, name := range []string{"GigabitEthernet1", "GigabitEthernet2", "GigabitEthernet3", "GigabitEthernet4"} {
		if interfaces[i].Name != name || interfaces[i].Type != "ethernetCsmacd" {
			t.Fatalf("interfaz %d = %+v", i, interfaces[i])
		}
	}
	gi1 := interfaces[0]
	since := time.Date(2026, 12, 4, 0, 19, 23, 781000, time.UTC)
	if *gi1.AdminStatus != "up" || *gi1.OperStatus != "up" || *gi1.SpeedBps != 1024000000 || *gi1.MAC != "0c:0b:57:10:00:00" ||
		*gi1.InOctets != 33547 || *gi1.OutOctets != 1903 || *gi1.InErrors != 0 || *gi1.OutDiscards != 0 || !gi1.CountersSince.Equal(since) {
		t.Fatalf("GigabitEthernet1 = %s", mustJSON(t, gi1))
	}
	if *interfaces[1].OperStatus != "down" {
		t.Fatalf("GigabitEthernet2 = %s", mustJSON(t, interfaces[1]))
	}
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestParseMemoryRules(t *testing.T) {
	pools := func(entries string) []byte {
		return []byte(`{"Cisco-IOS-XE-memory-oper:memory-statistics":{"memory-statistic":[` + entries + `]}}`)
	}
	lsmpi := `{"name":"lsmpi_io","total-memory":"100","used-memory":"99","free-memory":"1"}`
	processor := `{"name":"Processor","total-memory":"1000","used-memory":"250","free-memory":"750"}`

	// El orden de la lista no importa: se recorre completa.
	memory := parseMemory(pools(lsmpi + "," + processor))
	if memory == nil || memory.Percent != 25 || len(memory.Pools) != 2 || memory.Pools[0].Name != "lsmpi_io" {
		t.Fatalf("memoria = %+v", memory)
	}
	for name, body := range map[string][]byte{
		"sin Processor":     pools(lsmpi),
		"lista vacía":       pools(""),
		"valor inválido":    pools(lsmpi + `,{"name":"Processor","total-memory":"mil","used-memory":"1","free-memory":"1"}`),
		"total cero":        pools(`{"name":"Processor","total-memory":"0","used-memory":"0","free-memory":"0"}`),
		"valor faltante":    pools(`{"name":"Processor","total-memory":"1000","free-memory":"750"}`),
		"sin contenedor":    []byte(`{}`),
		"JSON inválido":     []byte(`{`),
		"usada mayor total": pools(`{"name":"Processor","total-memory":"10","used-memory":"11","free-memory":"0"}`),
	} {
		if got := parseMemory(body); got != nil {
			t.Errorf("%s: se esperaba null, se obtuvo %+v", name, got)
		}
	}
}

func TestParseCPUAndInterfaceRules(t *testing.T) {
	for body, want := range map[string]int{
		`{"Cisco-IOS-XE-process-cpu-oper:one-minute": 37}`:   37,
		`{"Cisco-IOS-XE-process-cpu-oper:one-minute": "12"}`: 12,
	} {
		if got := parseCPU([]byte(body)); got == nil || *got != want {
			t.Errorf("parseCPU(%s) = %v", body, got)
		}
	}
	for _, body := range []string{`{}`, `{"Cisco-IOS-XE-process-cpu-oper:one-minute": 101}`, `{"Cisco-IOS-XE-process-cpu-oper:one-minute": -1}`, `nada`} {
		if got := parseCPU([]byte(body)); got != nil {
			t.Errorf("parseCPU(%s) debe ser null, es %d", body, *got)
		}
	}

	logical := `{"ietf-interfaces:interfaces-state":{"interface":[
	  {"name":"Loopback0","type":"iana-if-type:softwareLoopback"},
	  {"name":"Tunnel1","type":"iana-if-type:tunnel"},
	  {"name":"Te0/0/1","type":"iana-if-type:ethernetCsmacd","statistics":{"in-octets":"x"}}]}}`
	got := parseInterfaces([]byte(logical))
	if len(got) != 1 || got[0].Name != "Te0/0/1" || got[0].InOctets != nil || got[0].CountersSince != nil {
		t.Fatalf("interfaces = %s", mustJSON(t, got))
	}
	if empty := parseInterfaces([]byte(`{"ietf-interfaces:interfaces-state":{"interface":[{"name":"Control Plane","type":"iana-if-type:other"}]}}`)); empty == nil || len(empty) != 0 {
		t.Fatalf("sin interfaces físicas debe ser [] y no null: %v", empty)
	}
	if parseInterfaces([]byte(`{}`)) != nil {
		t.Fatal("sin contenedor debe ser null")
	}
	many := make([]string, maxInterfaces+1)
	for i := range many {
		many[i] = `{"name":"Gi` + strings.Repeat("0", i%3) + string(rune('a'+i%26)) + `","type":"iana-if-type:ethernetCsmacd"}`
	}
	if parseInterfaces([]byte(`{"ietf-interfaces:interfaces-state":{"interface":[`+strings.Join(many, ",")+`]}}`)) != nil {
		t.Fatal("más de 256 interfaces debe ser null")
	}
}

// restconfServer simula el equipo con TLS. paths fija la respuesta de cada ruta.
func restconfServer(t *testing.T, paths map[string]func(http.ResponseWriter)) (*restconfSession, *int) {
	t.Helper()
	calls := 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		user, pass, ok := r.BasicAuth()
		if !ok || user != "pulso" || pass != "clave-de-prueba" || r.Header.Get("Accept") != "application/yang-data+json" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if handler, found := paths[r.URL.Path]; found {
			handler(w)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(server.Close)
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	addr := server.Listener.Addr().(*net.TCPAddr)
	dial := func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, addr.String())
	}
	session := newRESTCONFSession("127.0.0.1", netip.MustParseAddr("127.0.0.1"), addr.Port, "pulso", "clave-de-prueba", &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}, dial)
	return session, &calls
}

func serve(body []byte) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/yang-data+json")
		_, _ = w.Write(body)
	}
}

func TestSessionMetricsFromCSRResponses(t *testing.T) {
	session, calls := restconfServer(t, map[string]func(http.ResponseWriter){
		restconfCPUPath:        serve(fixture(t, "csr1000v-cpu.json")),
		restconfMemoryPath:     serve(fixture(t, "csr1000v-memoria.json")),
		restconfInterfacesPath: serve(fixture(t, "csr1000v-interfaces.json")),
	})
	metrics := session.metrics(t.Context(), 5*time.Second)
	if metrics.CPU == nil || *metrics.CPU != 1 || metrics.Memory == nil || metrics.Memory.Percent != 28.3 || len(metrics.Interfaces) != 4 {
		t.Fatalf("métricas = %s", mustJSON(t, metrics))
	}
	if *calls != 3 {
		t.Fatalf("se esperaban 3 consultas, hubo %d", *calls)
	}
}

func TestSessionMetricsFailIndependently(t *testing.T) {
	huge := []byte(`{"ietf-interfaces:interfaces-state":{"interface":[` + strings.Repeat(" ", maxMetricsBody) + `]}}`)
	session, _ := restconfServer(t, map[string]func(http.ResponseWriter){
		restconfCPUPath: serve(fixture(t, "csr1000v-cpu.json")),
		// La memoria no existe en este equipo (404) y las interfaces exceden 1 MiB.
		restconfInterfacesPath: serve(huge),
	})
	metrics := session.metrics(t.Context(), 5*time.Second)
	if metrics.CPU == nil || *metrics.CPU != 1 {
		t.Fatalf("la CPU debe medirse aunque fallen los otros modelos: %s", mustJSON(t, metrics))
	}
	if metrics.Memory != nil || metrics.Interfaces != nil {
		t.Fatalf("memoria e interfaces deben quedar null: %s", mustJSON(t, metrics))
	}
}

func TestSessionRejectsUntrustedCertificate(t *testing.T) {
	session, calls := restconfServer(t, map[string]func(http.ResponseWriter){restconfCPUPath: serve(fixture(t, "csr1000v-cpu.json"))})
	// Sin la CA del servidor la verificación TLS debe fallar.
	untrusted := newRESTCONFSession("127.0.0.1", netip.MustParseAddr("127.0.0.1"), session.port, "pulso", "clave-de-prueba", nil, (&net.Dialer{}).DialContext)
	if _, _, err := untrusted.get(t.Context(), "/restconf", 0); err == nil {
		t.Fatal("un certificado sin CA de confianza debe rechazarse")
	}
	if metrics := untrusted.metrics(t.Context(), time.Second); metrics.CPU != nil || metrics.Memory != nil || metrics.Interfaces != nil {
		t.Fatalf("sin TLS verificado no hay métricas: %s", mustJSON(t, metrics))
	}
	if *calls != 0 {
		t.Fatalf("el servidor no debió recibir peticiones: %d", *calls)
	}
}
