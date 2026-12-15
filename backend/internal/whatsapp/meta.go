package whatsapp

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// EnviadorMeta entrega plantillas mediante WhatsApp Cloud API.
type EnviadorMeta struct {
	cliente *http.Client
	baseURL string
	config  Config
}

func nuevoMeta(c Config) *EnviadorMeta {
	c.APIVersion = cmp.Or(c.APIVersion, "v25.0")
	c.Plantilla = cmp.Or(c.Plantilla, "alerta_monitor_red")
	c.Idioma = cmp.Or(c.Idioma, IdiomaPredeterminado)
	return &EnviadorMeta{
		cliente: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		baseURL: "https://graph.facebook.com",
		config:  c,
	}
}

func (e *EnviadorMeta) Enviar(ctx context.Context, telefono string, msg Mensaje) (string, error) {
	if len(msg.Parametros) != 5 {
		return "", errors.New("WhatsApp: la plantilla requiere cinco parámetros")
	}
	c := e.config
	parametros := make([]map[string]string, 0, len(msg.Parametros))
	for _, valor := range msg.Parametros {
		parametros = append(parametros, map[string]string{"type": "text", "text": valor})
	}
	cuerpo, err := json.Marshal(map[string]any{
		"messaging_product": "whatsapp", "to": strings.TrimPrefix(telefono, "+"), "type": "template",
		"template": map[string]any{
			"name": c.Plantilla, "language": map[string]string{"code": c.Idioma},
			"components": []map[string]any{{"type": "body", "parameters": parametros}},
		},
	})
	if err != nil {
		return "", errors.New("WhatsApp: no se pudo codificar el mensaje")
	}
	endpoint := e.baseURL + "/" + url.PathEscape(c.APIVersion) + "/" + url.PathEscape(c.PhoneNumberID) + "/messages"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(cuerpo))
	if err != nil {
		return "", errors.New("WhatsApp: no se pudo crear la solicitud")
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.cliente.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return "", errors.New("WhatsApp: se agotó el tiempo de espera de Meta")
		}
		return "", errors.New("WhatsApp: no se pudo conectar con Meta")
	}
	defer resp.Body.Close()
	var respuesta struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
		Error *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	err = json.NewDecoder(resp.Body).Decode(&respuesta)
	if respuesta.Error != nil {
		return "", errorMeta(resp.StatusCode, respuesta.Error.Code)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", errorMeta(resp.StatusCode, 0)
	}
	if err != nil || len(respuesta.Messages) == 0 || respuesta.Messages[0].ID == "" {
		return "", errors.New("WhatsApp: Meta no devolvió un ID de mensaje válido")
	}
	return respuesta.Messages[0].ID, nil
}

// La cola guarda el error. No incluir texto externo que pueda revelar credenciales.
func errorMeta(estado, codigo int) error {
	switch {
	case estado == http.StatusUnauthorized || codigo == 190:
		return errors.New("WhatsApp: token vencido o inválido. Renueva WHATSAPP_TOKEN")
	case codigo == 131030:
		return errors.New("WhatsApp: número de destino no autorizado. Agrégalo a los destinatarios permitidos en Meta")
	case codigo == 132001:
		return errors.New("WhatsApp: plantilla no aprobada o inexistente para el idioma configurado")
	case codigo == 132015 || codigo == 132016:
		return errors.New("WhatsApp: plantilla pausada o deshabilitada por Meta")
	default:
		return fmt.Errorf("WhatsApp: Meta rechazó el envío (HTTP %d, código %d)", estado, codigo)
	}
}
