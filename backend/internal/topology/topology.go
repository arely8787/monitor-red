// Package topology arma el mapa de la red: dispositivos y enlaces capturados
// por un admin, con el estado observado de cada enlace.
package topology

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"monitor-red/backend/internal/monitoring"
)

var (
	ErrNotFound       = errors.New("enlace no encontrado")
	ErrInterfaceInUse = errors.New("la interfaz ya pertenece a otro enlace")
	ErrDeviceNotFound = errors.New("el dispositivo del extremo no existe")
)

const (
	StateUp      = "up"
	StateDown    = "down"
	StateUnknown = "desconocido"

	// Una muestra con más de StaleIntervals intervalos de monitoreo ya no
	// describe el estado actual del extremo.
	StaleIntervals = 3
)

type Node struct {
	ID     int64  `json:"id"`
	Name   string `json:"nombre"`
	Type   string `json:"tipo"`
	IP     string `json:"ip"`
	Status string `json:"estado"`
}

// Endpoint es un extremo guardado: un dispositivo con interfaz, o un nombre
// externo (un equipo fuera del inventario).
type Endpoint struct {
	DeviceID  *int64
	Interface *string
	External  *string
}

type StoredLink struct {
	ID          int64
	Description string
	Endpoints   [2]Endpoint
	CreatedAt   time.Time
}

// Observation es la última muestra de un dispositivo. Interfaces nil significa
// que esa muestra no midió interfaces.
type Observation struct {
	SampledAt  time.Time
	Interfaces []monitoring.Interface
}

type Repository interface {
	Snapshot(ctx context.Context) ([]Node, []StoredLink, map[int64]Observation, error)
	Observations(ctx context.Context, deviceIDs []int64) (map[int64]Observation, error)
	Create(ctx context.Context, input Input) (StoredLink, error)
	Delete(ctx context.Context, id int64) error
}

type EndpointView struct {
	External   bool       `json:"externo"`
	DeviceID   *int64     `json:"deviceId"`
	Name       *string    `json:"nombre"`
	Interface  *string    `json:"interfaz"`
	Status     *string    `json:"estado"`
	ObservedAt *time.Time `json:"observadoEn"`
}

type LinkView struct {
	ID          int64           `json:"id"`
	Description string          `json:"descripcion"`
	Status      string          `json:"estado"`
	Endpoints   [2]EndpointView `json:"extremos"`
	CreatedAt   time.Time       `json:"createdAt"`
}

type View struct {
	Nodes []Node     `json:"nodos"`
	Links []LinkView `json:"enlaces"`
}

// EndpointInput admite {deviceId, interfaz} o {nombre} (extremo externo).
type EndpointInput struct {
	DeviceID  *int64  `json:"deviceId"`
	Interface *string `json:"interfaz"`
	Name      *string `json:"nombre"`
}

type Input struct {
	Endpoints   []EndpointInput `json:"extremos"`
	Description *string         `json:"descripcion"`
}

func cleanText(value, field string, minimum, maximum int) (string, error) {
	value = strings.TrimSpace(value)
	length := utf8.RuneCountInString(value)
	if length < minimum || length > maximum {
		return "", fmt.Errorf("%s debe tener de %d a %d caracteres", field, minimum, maximum)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("%s no admite caracteres de control", field)
		}
	}
	return value, nil
}

// Validate normaliza la entrada y devuelve los extremos a guardar.
func Validate(input Input) ([2]Endpoint, string, error) {
	var endpoints [2]Endpoint
	if len(input.Endpoints) != 2 {
		return endpoints, "", errors.New("un enlace debe tener exactamente dos extremos")
	}
	devicesCount := 0
	for i, raw := range input.Endpoints {
		switch {
		case raw.DeviceID != nil && raw.Interface != nil && raw.Name == nil:
			if *raw.DeviceID < 1 {
				return endpoints, "", errors.New("deviceId debe ser un entero positivo")
			}
			name, err := cleanText(*raw.Interface, "interfaz", 1, 64)
			if err != nil {
				return endpoints, "", err
			}
			id := *raw.DeviceID
			endpoints[i] = Endpoint{DeviceID: &id, Interface: &name}
			devicesCount++
		case raw.DeviceID == nil && raw.Interface == nil && raw.Name != nil:
			name, err := cleanText(*raw.Name, "nombre", 1, 64)
			if err != nil {
				return endpoints, "", err
			}
			endpoints[i] = Endpoint{External: &name}
		default:
			return endpoints, "", errors.New("cada extremo lleva deviceId e interfaz, o solo nombre si es externo")
		}
	}
	if devicesCount == 0 {
		return endpoints, "", errors.New("al menos un extremo debe ser un dispositivo registrado")
	}
	a, b := endpoints[0], endpoints[1]
	if a.DeviceID != nil && b.DeviceID != nil && *a.DeviceID == *b.DeviceID && *a.Interface == *b.Interface {
		return endpoints, "", errors.New("los dos extremos no pueden ser la misma interfaz")
	}
	description := ""
	if input.Description != nil {
		var err error
		if description, err = cleanText(*input.Description, "descripcion", 0, 255); err != nil {
			return endpoints, "", err
		}
	}
	return endpoints, description, nil
}

// endpointState aplica las reglas del contrato a un extremo con dispositivo.
func endpointState(name string, observation Observation, found bool, now time.Time, maxAge time.Duration) (string, *time.Time) {
	if !found || observation.Interfaces == nil {
		return StateUnknown, nil
	}
	observed := observation.SampledAt
	if maxAge > 0 && now.Sub(observed) > maxAge {
		return StateUnknown, &observed
	}
	for _, item := range observation.Interfaces {
		if item.Name != name {
			continue
		}
		if item.OperStatus == nil {
			return StateUnknown, &observed
		}
		switch *item.OperStatus {
		case "up":
			return StateUp, &observed
		case "down", "lowerLayerDown":
			return StateDown, &observed
		}
		return StateUnknown, &observed
	}
	return StateUnknown, &observed
}

// BuildLink calcula el estado de cada extremo y del enlace. Los extremos
// externos no cuentan: down si algún extremo medido está caído, up si todos
// los extremos con dispositivo están up, desconocido en otro caso.
func BuildLink(link StoredLink, observations map[int64]Observation, now time.Time, maxAge time.Duration) LinkView {
	view := LinkView{ID: link.ID, Description: link.Description, CreatedAt: link.CreatedAt}
	anyDown, allUp := false, true
	for i, endpoint := range link.Endpoints {
		if endpoint.DeviceID == nil {
			view.Endpoints[i] = EndpointView{External: true, Name: endpoint.External}
			continue
		}
		observation, found := observations[*endpoint.DeviceID]
		state, observed := endpointState(*endpoint.Interface, observation, found, now, maxAge)
		view.Endpoints[i] = EndpointView{DeviceID: endpoint.DeviceID, Interface: endpoint.Interface, Status: &state, ObservedAt: observed}
		anyDown = anyDown || state == StateDown
		allUp = allUp && state == StateUp
	}
	switch {
	case anyDown:
		view.Status = StateDown
	case allUp:
		view.Status = StateUp
	default:
		view.Status = StateUnknown
	}
	return view
}

func Build(nodes []Node, links []StoredLink, observations map[int64]Observation, now time.Time, maxAge time.Duration) View {
	view := View{Nodes: nodes, Links: make([]LinkView, 0, len(links))}
	if view.Nodes == nil {
		view.Nodes = []Node{}
	}
	for _, link := range links {
		view.Links = append(view.Links, BuildLink(link, observations, now, maxAge))
	}
	return view
}

// DeviceIDs devuelve los dispositivos de los extremos, sin repetir.
func DeviceIDs(endpoints [2]Endpoint) []int64 {
	ids := make([]int64, 0, 2)
	for _, endpoint := range endpoints {
		if endpoint.DeviceID != nil && (len(ids) == 0 || ids[0] != *endpoint.DeviceID) {
			ids = append(ids, *endpoint.DeviceID)
		}
	}
	return ids
}
