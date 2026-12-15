package whatsapp

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestEnviadorMeta(t *testing.T) {
	for _, tc := range []struct {
		nombre           string
		estado           int
		respuesta, fallo string
	}{
		{"aceptado", 200, `{"messages":[{"id":"wamid.123"}]}`, ""},
		{"sin autorización", 401, `{}`, "token vencido"},
		{"token vencido", 400, `{"error":{"code":190}}`, "token vencido"},
		{"destinatario", 400, `{"error":{"code":131030}}`, "número de destino no autorizado"},
		{"plantilla", 400, `{"error":{"code":132001}}`, "plantilla no aprobada"},
		{"error desconocido", 400, `{"error":{"code":100,"message":"%s"}}`, "HTTP 400"},
		{"sin id", 200, `{"messages":[]}`, "ID de mensaje"},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			cfg := Config{Proveedor: ProveedorMeta, Token: rand.Text(), PhoneNumberID: "123"}
			proveedor, aviso := Nuevo(cfg)
			e, ok := proveedor.(*EnviadorMeta)
			if !ok || aviso != "" || e.cliente.Timeout != 10*time.Second {
				t.Fatal("configuración de Meta incorrecta")
			}
			servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.RequestURI != "/v25.0/123/messages" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Authorization") != "Bearer "+cfg.Token {
					t.Error("método, ruta o cabeceras incorrectos")
				}
				var recibido, esperado any
				const plantilla = `{"messaging_product":"whatsapp","to":"527711234567","type":"template",
 "template":{"name":"alerta_monitor_red","language":{"code":"es_MX"},
 "components":[{"type":"body","parameters":[
 {"type":"text","text":"Crítico"},{"type":"text","text":"Router"},
 {"type":"text","text":"Sin respuesta"},{"type":"text","text":"12:30"},
 {"type":"text","text":"Revisar conexión"}]}]}}`
				if json.NewDecoder(r.Body).Decode(&recibido) != nil || json.Unmarshal([]byte(plantilla), &esperado) != nil || !reflect.DeepEqual(recibido, esperado) {
					t.Error("plantilla o parámetros incorrectos")
				}
				w.WriteHeader(tc.estado)
				fmt.Fprint(w, strings.ReplaceAll(tc.respuesta, "%s", cfg.Token))
			}))
			defer servidor.Close()
			e.baseURL = servidor.URL
			id, err := e.Enviar(t.Context(), "+527711234567", Mensaje{Parametros: []string{"Crítico", "Router", "Sin respuesta", "12:30", "Revisar conexión"}})
			if tc.fallo == "" {
				if err != nil || id != "wamid.123" {
					t.Fatal("no se recuperó el ID de Meta")
				}
			} else if id != "" || err == nil || !strings.Contains(err.Error(), tc.fallo) || strings.Contains(err.Error(), cfg.Token) {
				t.Fatalf("se esperaba un error seguro que incluyera %q", tc.fallo)
			}
		})
	}
}
