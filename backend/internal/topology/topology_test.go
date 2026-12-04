package topology

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"monitor-red/backend/internal/monitoring"
)

func ptr[T any](value T) *T { return &value }

func TestValidate(t *testing.T) {
	device := func(id int64, name string) EndpointInput {
		return EndpointInput{DeviceID: ptr(id), Interface: ptr(name)}
	}
	external := func(name string) EndpointInput { return EndpointInput{Name: ptr(name)} }

	endpoints, description, err := Validate(Input{Endpoints: []EndpointInput{device(1, "  GigabitEthernet1 "), external(" Host virbr0 ")}, Description: ptr(" Gi1 hacia virbr0 ")})
	if err != nil {
		t.Fatal(err)
	}
	if *endpoints[0].DeviceID != 1 || *endpoints[0].Interface != "GigabitEthernet1" || *endpoints[1].External != "Host virbr0" || endpoints[1].DeviceID != nil || description != "Gi1 hacia virbr0" {
		t.Fatalf("normalización: %+v %+v %q", endpoints[0], endpoints[1], description)
	}
	if _, _, err := Validate(Input{Endpoints: []EndpointInput{device(1, "Gi1"), device(1, "Gi2")}}); err != nil {
		t.Fatalf("dos interfaces del mismo equipo deben aceptarse: %v", err)
	}

	cases := map[string]Input{
		"un extremo":             {Endpoints: []EndpointInput{device(1, "Gi1")}},
		"tres extremos":          {Endpoints: []EndpointInput{device(1, "Gi1"), device(2, "Gi1"), device(3, "Gi1")}},
		"dos externos":           {Endpoints: []EndpointInput{external("a"), external("b")}},
		"misma interfaz":         {Endpoints: []EndpointInput{device(1, "Gi1"), device(1, " Gi1 ")}},
		"deviceId sin interfaz":  {Endpoints: []EndpointInput{{DeviceID: ptr(int64(1))}, external("b")}},
		"externo con deviceId":   {Endpoints: []EndpointInput{device(1, "Gi1"), {DeviceID: ptr(int64(2)), Interface: ptr("Gi1"), Name: ptr("x")}}},
		"extremo vacío":          {Endpoints: []EndpointInput{device(1, "Gi1"), {}}},
		"deviceId cero":          {Endpoints: []EndpointInput{device(0, "Gi1"), external("b")}},
		"interfaz vacía":         {Endpoints: []EndpointInput{device(1, "   "), external("b")}},
		"interfaz larga":         {Endpoints: []EndpointInput{device(1, strings.Repeat("x", 65)), external("b")}},
		"nombre externo largo":   {Endpoints: []EndpointInput{device(1, "Gi1"), external(strings.Repeat("x", 65))}},
		"carácter de control":    {Endpoints: []EndpointInput{device(1, "Gi\x001"), external("b")}},
		"descripción muy larga":  {Endpoints: []EndpointInput{device(1, "Gi1"), external("b")}, Description: ptr(strings.Repeat("x", 256))},
		"descripción de control": {Endpoints: []EndpointInput{device(1, "Gi1"), external("b")}, Description: ptr("a\tb")},
	}
	for name, input := range cases {
		if _, _, err := Validate(input); err == nil {
			t.Errorf("%s: debía rechazarse", name)
		}
	}
	if _, _, err := Validate(Input{Endpoints: []EndpointInput{device(1, strings.Repeat("ñ", 64)), external(strings.Repeat("é", 64))}}); err != nil {
		t.Fatalf("64 caracteres (no bytes) deben aceptarse: %v", err)
	}
}

func TestEndpointState(t *testing.T) {
	now := time.Date(2026, 12, 4, 1, 0, 0, 0, time.UTC)
	maxAge := StaleIntervals * time.Minute
	sampled := now.Add(-time.Minute)
	measured := func(status *string) Observation {
		return Observation{SampledAt: sampled, Interfaces: []monitoring.Interface{{Name: "Gi2", OperStatus: ptr("up")}, {Name: "Gi1", OperStatus: status}}}
	}
	cases := []struct {
		name        string
		observation Observation
		found       bool
		at          time.Time
		state       string
		observed    bool
	}{
		{"up", measured(ptr("up")), true, now, StateUp, true},
		{"down", measured(ptr("down")), true, now, StateDown, true},
		{"lowerLayerDown", measured(ptr("lowerLayerDown")), true, now, StateDown, true},
		{"testing", measured(ptr("testing")), true, now, StateUnknown, true},
		{"sin estadoOper", measured(nil), true, now, StateUnknown, true},
		{"sin muestras", Observation{}, false, now, StateUnknown, false},
		{"muestra sin interfaces", Observation{SampledAt: sampled}, true, now, StateUnknown, false},
		{"interfaz no medida", Observation{SampledAt: sampled, Interfaces: []monitoring.Interface{{Name: "Gi2", OperStatus: ptr("up")}}}, true, now, StateUnknown, true},
		{"justo en el límite", measured(ptr("up")), true, sampled.Add(maxAge), StateUp, true},
		{"muestra vieja", measured(ptr("down")), true, sampled.Add(maxAge + time.Second), StateUnknown, true},
	}
	for _, tc := range cases {
		state, observed := endpointState("Gi1", tc.observation, tc.found, tc.at, maxAge)
		if state != tc.state || (observed != nil) != tc.observed || (observed != nil && !observed.Equal(sampled)) {
			t.Errorf("%s: estado = %s, observadoEn = %v", tc.name, state, observed)
		}
	}
}

func TestBuildLinkStates(t *testing.T) {
	now := time.Date(2026, 12, 4, 1, 0, 0, 0, time.UTC)
	observations := map[int64]Observation{
		1: {SampledAt: now, Interfaces: []monitoring.Interface{{Name: "Gi1", OperStatus: ptr("up")}, {Name: "Gi2", OperStatus: ptr("down")}}},
		2: {SampledAt: now},
	}
	device := func(id int64, name string) Endpoint { return Endpoint{DeviceID: ptr(id), Interface: ptr(name)} }
	external := Endpoint{External: ptr("Host virbr0")}
	cases := []struct {
		name      string
		endpoints [2]Endpoint
		state     string
	}{
		{"up hacia externo", [2]Endpoint{device(1, "Gi1"), external}, StateUp},
		{"down hacia externo", [2]Endpoint{external, device(1, "Gi2")}, StateDown},
		{"interfaz no medida en el otro extremo", [2]Endpoint{device(1, "Gi1"), device(1, "Gi9")}, StateUnknown},
		{"down gana a desconocido", [2]Endpoint{device(1, "Gi2"), device(2, "eth0")}, StateDown},
		{"up y desconocido", [2]Endpoint{device(1, "Gi1"), device(2, "eth0")}, StateUnknown},
		{"sin muestras hacia externo", [2]Endpoint{device(9, "Gi1"), external}, StateUnknown},
	}
	for _, tc := range cases {
		view := BuildLink(StoredLink{ID: 3, Endpoints: tc.endpoints}, observations, now, time.Minute)
		if view.Status != tc.state {
			t.Errorf("%s: estado = %s, se esperaba %s", tc.name, view.Status, tc.state)
		}
	}
	both := BuildLink(StoredLink{Endpoints: [2]Endpoint{device(1, "Gi1"), device(1, "Gi1")}}, map[int64]Observation{1: observations[1]}, now, time.Minute)
	if both.Status != StateUp {
		t.Errorf("todos los extremos medidos up debe ser up: %s", both.Status)
	}

	raw, err := json.Marshal(BuildLink(StoredLink{ID: 3, Description: "Gi1 hacia virbr0", Endpoints: [2]Endpoint{device(1, "Gi1"), external}, CreatedAt: now}, observations, now, time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":3,"descripcion":"Gi1 hacia virbr0","estado":"up","extremos":[` +
		`{"externo":false,"deviceId":1,"nombre":null,"interfaz":"Gi1","estado":"up","observadoEn":"2026-12-04T01:00:00Z"},` +
		`{"externo":true,"deviceId":null,"nombre":"Host virbr0","interfaz":null,"estado":null,"observadoEn":null}],` +
		`"createdAt":"2026-12-04T01:00:00Z"}`
	if string(raw) != want {
		t.Fatalf("JSON:\n%s\nse esperaba:\n%s", raw, want)
	}

	empty, _ := json.Marshal(Build(nil, nil, nil, now, time.Minute))
	if string(empty) != `{"nodos":[],"enlaces":[]}` {
		t.Fatalf("sin datos debe ser arreglos vacíos: %s", empty)
	}
}
