package whatsapp

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestEnviadorLogEscribeMensajeConTelefonoEnmascarado(t *testing.T) {
	var salida string
	e := EnviadorLog{Logf: func(format string, args ...any) { salida = fmt.Sprintf(format, args...) }}
	id, err := e.Enviar(context.Background(), "+527711234567", Mensaje{Texto: "🔴 Alerta CRÍTICA"})
	if err != nil || id != "" {
		t.Fatalf("resultado inesperado: id=%q err=%v", id, err)
	}
	if !strings.Contains(salida, "+52771****567") || !strings.Contains(salida, "🔴 Alerta CRÍTICA") {
		t.Fatalf("salida inesperada: %q", salida)
	}
	if strings.Contains(salida, "7711234567") {
		t.Fatalf("el log expone el teléfono completo: %q", salida)
	}
}

func TestEnviadorLogRespetaCancelacion(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (EnviadorLog{Logf: func(string, ...any) {}}).Enviar(ctx, "+527711234567", Mensaje{}); err == nil {
		t.Fatal("envió con el contexto cancelado")
	}
}

func TestNuevoNuncaFalla(t *testing.T) {
	casos := []struct {
		nombre string
		cfg    Config
		aviso  []string
	}{
		{"log", Config{Proveedor: ProveedorLog}, nil},
		{"meta sin credenciales", Config{Proveedor: ProveedorMeta}, []string{"WHATSAPP_TOKEN", "WHATSAPP_PHONE_NUMBER_ID"}},
		{"meta sin phone number id", Config{Proveedor: ProveedorMeta, Token: "secreto"}, []string{"WHATSAPP_PHONE_NUMBER_ID"}},
		{"meta completo", Config{Proveedor: ProveedorMeta, Token: "secreto", PhoneNumberID: "123"}, []string{"todavía no está disponible"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e, aviso := Nuevo(c.cfg)
			if e == nil {
				t.Fatal("sin enviador")
			}
			if len(c.aviso) == 0 && aviso != "" {
				t.Fatalf("aviso inesperado: %q", aviso)
			}
			for _, parte := range c.aviso {
				if !strings.Contains(aviso, parte) {
					t.Fatalf("el aviso %q no menciona %q", aviso, parte)
				}
			}
			if strings.Contains(aviso, "secreto") {
				t.Fatal("el aviso expone el token")
			}
		})
	}
}

func TestEnmascarar(t *testing.T) {
	for entrada, esperado := range map[string]string{
		"+527711234567": "+52771****567",
		"+14155550123":  "+14155****123",
		"":              "****",
		"+5212":         "****",
	} {
		if got := Enmascarar(entrada); got != esperado {
			t.Errorf("Enmascarar(%q) = %q, se esperaba %q", entrada, got, esperado)
		}
	}
}
