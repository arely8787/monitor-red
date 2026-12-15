package alerts

import (
	"slices"
	"testing"
)

func iface(name, kind, admin, oper string) InterfaceState {
	state := InterfaceState{Name: name, Type: kind}
	if admin != "" {
		state.Admin = &admin
	}
	if oper != "" {
		state.Oper = &oper
	}
	return state
}

func names(list []InterfaceState) []string {
	out := make([]string, 0, len(list))
	for _, item := range list {
		out = append(out, item.Name)
	}
	return out
}

func TestInterfaceChanges(t *testing.T) {
	const eth = "ethernetCsmacd"
	previous := []InterfaceState{
		iface("Gi1", eth, "up", "up"),
		iface("Gi2", eth, "up", "up"),
		iface("Gi3", eth, "up", "down"), // nunca estuvo arriba
		iface("Gi4", eth, "up", "up"),
		iface("Gi5", "gigabitEthernet", "up", "up"),
		iface("Tu0", "tunnel", "up", "up"),
		iface("Gi6", eth, "up", "up"),
	}
	current := []InterfaceState{
		iface("Gi1", eth, "up", "down"),                         // se cayó: abre
		iface("Gi2", eth, "down", "down"),                       // shutdown a propósito: no abre
		iface("Gi3", eth, "up", "down"),                         // ya estaba caída: no abre
		iface("Gi4", eth, "up", "up"),                           // sigue arriba
		iface("Gi5", "gigabitEthernet", "up", "lowerLayerDown"), // abre
		iface("Tu0", "tunnel", "up", "down"),                    // lógica: no abre
		iface("Gi6", eth, "up", ""),                             // sin dato: nada
		iface("Gi7", eth, "up", "down"),                         // nueva, sin muestra previa: no abre
	}
	toOpen, toResolve := InterfaceChanges(previous, current, map[string]bool{})
	if got := names(toOpen); !slices.Equal(got, []string{"Gi1", "Gi5"}) || len(toResolve) != 0 {
		t.Fatalf("abrir %v, resolver %v", got, toResolve)
	}

	// Con la alerta abierta: no duplica mientras sigue caída y resuelve al volver.
	open := map[string]bool{"Gi1": true, "Gi5": true, "Gi6": true}
	again := []InterfaceState{
		iface("Gi1", eth, "up", "down"),
		iface("Gi5", "gigabitEthernet", "up", "up"),
		iface("Gi6", eth, "up", ""),
	}
	toOpen, toResolve = InterfaceChanges(current, again, open)
	if len(toOpen) != 0 || !slices.Equal(toResolve, []string{"Gi5"}) {
		t.Fatalf("abrir %v, resolver %v", names(toOpen), toResolve)
	}

	// Sin muestra anterior no se abre nada.
	if toOpen, _ := InterfaceChanges(nil, current, nil); len(toOpen) != 0 {
		t.Fatalf("sin muestra previa: %v", names(toOpen))
	}
}
