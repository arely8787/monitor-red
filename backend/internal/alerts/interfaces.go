package alerts

// InterfaceDown es la alerta de nivel medio de una interfaz física caída
// (Tarea 5c). Abre ticket de prioridad Media.
const InterfaceDown = "interfaz_caida"

// InterfaceState es el estado de una interfaz en una muestra.
type InterfaceState struct {
	Name  string
	Type  string // tipo IANA sin prefijo, por ejemplo ethernetCsmacd
	Admin *string
	Oper  *string
}

// Tipos IANA de interfaces físicas Ethernet. Quedan fuera loopback, VLAN,
// túneles y demás interfaces lógicas.
var physicalTypes = map[string]bool{
	"ethernetCsmacd":  true,
	"fastEther":       true,
	"fastEtherFX":     true,
	"gigabitEthernet": true,
}

func (i InterfaceState) physical() bool { return physicalTypes[i.Type] }
func (i InterfaceState) operIs(values ...string) bool {
	if i.Oper == nil {
		return false
	}
	for _, v := range values {
		if *i.Oper == v {
			return true
		}
	}
	return false
}

// IsDown indica si el estado operativo es de caída.
func (i InterfaceState) IsDown() bool { return i.operIs("down", "lowerLayerDown") }

// InterfaceChanges compara la muestra anterior con interfaces medidas y la
// actual. Abre cuando una interfaz física que estaba arriba pasa a caída y su
// estado administrativo sigue en up (un shutdown a propósito no alerta).
// Resuelve con la primera muestra en que la interfaz vuelve a up. Una interfaz
// sin dato en la muestra actual no cambia nada.
func InterfaceChanges(previous, current []InterfaceState, open map[string]bool) (toOpen []InterfaceState, toResolve []string) {
	wasUp := make(map[string]bool, len(previous))
	for _, item := range previous {
		wasUp[item.Name] = item.operIs("up")
	}
	for _, item := range current {
		if !item.physical() {
			continue
		}
		switch {
		case open[item.Name] && item.operIs("up"):
			toResolve = append(toResolve, item.Name)
		case !open[item.Name] && wasUp[item.Name] && item.IsDown() &&
			item.Admin != nil && *item.Admin == "up":
			toOpen = append(toOpen, item)
		}
	}
	return toOpen, toResolve
}
