package monitoring

import (
	"bytes"
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Rutas RESTCONF de IOS-XE 16.8. Para la CPU se pide solo la hoja one-minute:
// el contenedor completo incluye la lista de procesos (cerca de 200 KB).
const (
	restconfCPUPath        = "/restconf/data/Cisco-IOS-XE-process-cpu-oper:cpu-usage/cpu-utilization/one-minute"
	restconfMemoryPath     = "/restconf/data/Cisco-IOS-XE-memory-oper:memory-statistics"
	restconfInterfacesPath = "/restconf/data/ietf-interfaces:interfaces-state"

	maxMetricsBody   = 1 << 20
	maxInterfaces    = 256
	memoryPercentKey = "Processor"
)

// Metrics agrupa las mediciones de una muestra. Un campo nil no se midió.
type Metrics struct {
	CPU        *int
	Memory     *Memory
	Interfaces []Interface
}

type Memory struct {
	Percent    float64      `json:"porcentaje"`
	TotalBytes uint64       `json:"totalBytes"`
	UsedBytes  uint64       `json:"usadaBytes"`
	Pools      []MemoryPool `json:"pools"`
}

type MemoryPool struct {
	Name       string `json:"nombre"`
	TotalBytes uint64 `json:"totalBytes"`
	UsedBytes  uint64 `json:"usadaBytes"`
	FreeBytes  uint64 `json:"libreBytes"`
}

type Interface struct {
	Name          string     `json:"nombre"`
	Type          string     `json:"tipo"`
	AdminStatus   *string    `json:"estadoAdmin"`
	OperStatus    *string    `json:"estadoOper"`
	SpeedBps      *uint64    `json:"velocidadBps"`
	MAC           *string    `json:"mac"`
	InOctets      *uint64    `json:"bytesEntrada"`
	OutOctets     *uint64    `json:"bytesSalida"`
	InErrors      *uint64    `json:"erroresEntrada"`
	OutErrors     *uint64    `json:"erroresSalida"`
	InDiscards    *uint64    `json:"descartesEntrada"`
	OutDiscards   *uint64    `json:"descartesSalida"`
	CountersSince *time.Time `json:"contadoresDesde"`
}

// Tipos IANA que no son interfaces físicas. "other" incluye "Control Plane".
var logicalInterfaceTypes = map[string]bool{
	"other":            true,
	"softwareLoopback": true,
	"tunnel":           true,
	"propVirtual":      true,
	"l2vlan":           true,
	"l3ipvlan":         true,
	"ieee8023adLag":    true,
}

// yangUint lee un entero sin signo de YANG JSON. RFC 7951 codifica los de
// 64 bits como texto y los demás como número; se aceptan las dos formas.
func yangUint(raw json.RawMessage) (uint64, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return 0, false
	}
	text := string(raw)
	if raw[0] == '"' {
		if err := json.Unmarshal(raw, &text); err != nil {
			return 0, false
		}
	}
	value, err := strconv.ParseUint(text, 10, 64)
	return value, err == nil
}

func optionalUint(raw json.RawMessage) *uint64 {
	if value, ok := yangUint(raw); ok {
		return &value
	}
	return nil
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func parseCPU(body []byte) *int {
	var payload map[string]json.RawMessage
	if json.Unmarshal(body, &payload) != nil {
		return nil
	}
	value, ok := yangUint(payload["Cisco-IOS-XE-process-cpu-oper:one-minute"])
	if !ok || value > 100 {
		return nil
	}
	cpu := int(value)
	return &cpu
}

// parseMemory recorre la lista completa de pools. El porcentaje sale solo del
// pool Processor; si falta o algún pool trae valores inválidos, devuelve nil.
func parseMemory(body []byte) *Memory {
	var payload struct {
		Statistics *struct {
			List []struct {
				Name  string          `json:"name"`
				Total json.RawMessage `json:"total-memory"`
				Used  json.RawMessage `json:"used-memory"`
				Free  json.RawMessage `json:"free-memory"`
			} `json:"memory-statistic"`
		} `json:"Cisco-IOS-XE-memory-oper:memory-statistics"`
	}
	if json.Unmarshal(body, &payload) != nil || payload.Statistics == nil {
		return nil
	}
	memory := Memory{Pools: make([]MemoryPool, 0, len(payload.Statistics.List))}
	found := false
	for _, entry := range payload.Statistics.List {
		total, okTotal := yangUint(entry.Total)
		used, okUsed := yangUint(entry.Used)
		free, okFree := yangUint(entry.Free)
		if entry.Name == "" || !okTotal || !okUsed || !okFree {
			return nil
		}
		memory.Pools = append(memory.Pools, MemoryPool{Name: entry.Name, TotalBytes: total, UsedBytes: used, FreeBytes: free})
		if entry.Name == memoryPercentKey {
			if total == 0 || used > total {
				return nil
			}
			found = true
			memory.TotalBytes, memory.UsedBytes = total, used
			memory.Percent = math.Round(float64(used)/float64(total)*10000) / 100
		}
	}
	if !found {
		return nil
	}
	return &memory
}

// parseInterfaces devuelve las interfaces físicas ordenadas por nombre. Un
// arreglo vacío significa que se midió y no hay interfaces físicas.
func parseInterfaces(body []byte) []Interface {
	type statistics struct {
		Discontinuity string          `json:"discontinuity-time"`
		InOctets      json.RawMessage `json:"in-octets"`
		OutOctets     json.RawMessage `json:"out-octets"`
		InErrors      json.RawMessage `json:"in-errors"`
		OutErrors     json.RawMessage `json:"out-errors"`
		InDiscards    json.RawMessage `json:"in-discards"`
		OutDiscards   json.RawMessage `json:"out-discards"`
	}
	var payload struct {
		State *struct {
			List []struct {
				Name        string          `json:"name"`
				Type        string          `json:"type"`
				AdminStatus string          `json:"admin-status"`
				OperStatus  string          `json:"oper-status"`
				Speed       json.RawMessage `json:"speed"`
				MAC         string          `json:"phys-address"`
				Statistics  statistics      `json:"statistics"`
			} `json:"interface"`
		} `json:"ietf-interfaces:interfaces-state"`
	}
	if json.Unmarshal(body, &payload) != nil || payload.State == nil {
		return nil
	}
	result := make([]Interface, 0, len(payload.State.List))
	for _, entry := range payload.State.List {
		kind := entry.Type
		if i := strings.LastIndex(kind, ":"); i >= 0 {
			kind = kind[i+1:]
		}
		if entry.Name == "" || logicalInterfaceTypes[kind] {
			continue
		}
		item := Interface{
			Name:        entry.Name,
			Type:        kind,
			AdminStatus: optionalString(entry.AdminStatus),
			OperStatus:  optionalString(entry.OperStatus),
			SpeedBps:    optionalUint(entry.Speed),
			MAC:         optionalString(entry.MAC),
			InOctets:    optionalUint(entry.Statistics.InOctets),
			OutOctets:   optionalUint(entry.Statistics.OutOctets),
			InErrors:    optionalUint(entry.Statistics.InErrors),
			OutErrors:   optionalUint(entry.Statistics.OutErrors),
			InDiscards:  optionalUint(entry.Statistics.InDiscards),
			OutDiscards: optionalUint(entry.Statistics.OutDiscards),
		}
		if since, err := time.Parse(time.RFC3339Nano, entry.Statistics.Discontinuity); err == nil {
			since = since.UTC()
			item.CountersSince = &since
		}
		result = append(result, item)
	}
	if len(result) > maxInterfaces {
		return nil
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}
