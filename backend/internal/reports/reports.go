// Package reports arma el reporte de incidentes de disponibilidad por rango.
//
// El cálculo replica el que hacía la pantalla de Reportes en el navegador
// (frontend/src/pages/Reportes.vue): cada fecha se lleva a milisegundos
// enteros, como Date.parse, y el orden, los empates y el redondeo del CSV
// siguen las mismas reglas para que ambos den exactamente lo mismo.
package reports

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"monitor-red/backend/internal/alerts"
)

const (
	DefaultRange = 7 * 24 * time.Hour
	MaxRange     = 92 * 24 * time.Hour
)

// ErrCursorNotFound indica un cursor que no corresponde a ninguna alerta.
var ErrCursorNotFound = errors.New("cursor inválido")

// Query describe el rango ya validado. Until es el corte: nunca posterior a
// la hora de la petición. Las dos fechas van truncadas a milisegundos.
type Query struct {
	From     time.Time
	Until    time.Time
	DeviceID *int64
	Cursor   *int64
}

// Data es lo que entrega el almacenamiento: las alertas de caída que pueden
// tocar el rango (un superconjunto basta; el filtro exacto se hace aquí) y,
// si se pidió cursor, el inicio de esa alerta.
type Data struct {
	Alerts      []alerts.Alert
	CursorStart *time.Time
}

type Repository interface {
	Load(context.Context, Query) (Data, error)
}

type Incident struct {
	alerts.Alert
	MsInRange int64 `json:"msEnRango"`
}

type Longest struct {
	AlertID  int64  `json:"alertId"`
	DeviceID *int64 `json:"deviceId"`
	Device   string `json:"dispositivo"`
	Ms       int64  `json:"ms"`
}

type Summary struct {
	Incidents       int      `json:"incidentes"`
	AffectedDevices int      `json:"equiposAfectados"`
	MsTotal         int64    `json:"msTotal"`
	Longest         *Longest `json:"masLargo"`
}

type DeviceRow struct {
	DeviceID    *int64    `json:"deviceId"`
	Device      string    `json:"dispositivo"`
	Incidents   int       `json:"incidentes"`
	MsTotal     int64     `json:"msTotal"`
	MsMax       int64     `json:"msMax"`
	LastStarted time.Time `json:"ultimoInicio"`
}

type Report struct {
	From       time.Time   `json:"desde"`
	Until      time.Time   `json:"hasta"`
	Summary    Summary     `json:"resumen"`
	ByDevice   []DeviceRow `json:"porEquipo"`
	Items      []Incident  `json:"items"`
	NextCursor *int64      `json:"nextCursor"`
}

func millis(t time.Time) int64 { return t.UnixMilli() }

// Incidents filtra las alertas de caída que tocan [from, until] y calcula
// el tiempo dentro del rango. until es el corte que se usa como fin de las
// alertas abiertas. Devuelve el orden del reporte: inicio descendente y, en
// empates, ID descendente.
func Incidents(list []alerts.Alert, from, until time.Time) []Incident {
	desde, fin := millis(from), millis(until)
	out := make([]Incident, 0, len(list))
	for _, alert := range list {
		if alert.Type != alerts.AvailabilityOutage {
			continue
		}
		ini := millis(alert.StartedAt)
		res := fin
		if alert.ResolvedAt != nil {
			res = millis(*alert.ResolvedAt)
		}
		if res < desde || ini > fin {
			continue
		}
		out = append(out, Incident{Alert: alert, MsInRange: max(0, min(res, fin)-max(ini, desde))})
	}
	sort.SliceStable(out, func(i, j int) bool { return before(out[i].Alert, out[j].Alert) })
	return out
}

// before indica si a va antes que b en el reporte.
func before(a, b alerts.Alert) bool {
	if x, y := millis(a.StartedAt), millis(b.StartedAt); x != y {
		return x > y
	}
	return a.ID > b.ID
}

// Summarize calcula el resumen y la tabla por equipo sobre todo el rango.
func Summarize(items []Incident) (Summary, []DeviceRow) {
	summary := Summary{Incidents: len(items)}
	rows := make([]DeviceRow, 0)
	index := map[string]int{}
	for _, item := range items {
		summary.MsTotal += item.MsInRange
		if summary.Longest == nil || item.MsInRange > summary.Longest.Ms {
			summary.Longest = &Longest{AlertID: item.ID, DeviceID: item.DeviceID, Device: item.Device, Ms: item.MsInRange}
		}
		key := "n:" + item.Device
		if item.DeviceID != nil {
			key = "d:" + strconv.FormatInt(*item.DeviceID, 10)
		}
		i, ok := index[key]
		if !ok {
			i = len(rows)
			index[key] = i
			rows = append(rows, DeviceRow{DeviceID: item.DeviceID, Device: item.Device, LastStarted: item.StartedAt})
		}
		row := &rows[i]
		row.Incidents++
		row.MsTotal += item.MsInRange
		row.MsMax = max(row.MsMax, item.MsInRange)
		if millis(item.StartedAt) > millis(row.LastStarted) {
			row.LastStarted = item.StartedAt
		}
	}
	// Estable: en empates conserva el orden de aparición, como Array.sort.
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].MsTotal > rows[j].MsTotal })
	summary.AffectedDevices = len(rows)
	return summary, rows
}

// Page devuelve los incidentes posteriores al cursor (por inicio e ID) y el
// siguiente cursor, o nil si es la última página.
func Page(items []Incident, cursorID *int64, cursorStart *time.Time, limit int) ([]Incident, *int64) {
	start := 0
	if cursorID != nil && cursorStart != nil {
		key := alerts.Alert{ID: *cursorID, StartedAt: *cursorStart}
		start = sort.Search(len(items), func(i int) bool { return before(key, items[i].Alert) })
	}
	rest := items[start:]
	if len(rest) <= limit {
		return rest, nil
	}
	page := rest[:limit]
	next := page[limit-1].ID
	return page, &next
}

// Build arma la respuesta JSON.
func Build(query Query, data Data, limit int) Report {
	all := Incidents(data.Alerts, query.From, query.Until)
	summary, rows := Summarize(all)
	page, next := Page(all, query.Cursor, data.CursorStart, limit)
	return Report{From: query.From, Until: query.Until, Summary: summary, ByDevice: rows, Items: page, NextCursor: next}
}

// FormatTime da el mismo texto que las fechas del JSON.
func FormatTime(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

// Filename es el nombre del CSV con las fechas UTC del rango.
func Filename(from, until time.Time) string {
	return fmt.Sprintf("incidentes-%s-a-%s.csv", from.UTC().Format(time.DateOnly), until.UTC().Format(time.DateOnly))
}

var csvHeader = []string{"alerta_id", "equipo", "equipo_id", "tipo", "severidad", "estado", "inicio_utc", "fin_utc", "segundos_en_rango"}

// CSV genera el archivo completo: UTF-8 con BOM, CRLF entre filas y sin
// salto final, todos los campos entre comillas y con protección contra
// fórmulas.
func CSV(items []Incident) []byte {
	var b strings.Builder
	b.WriteString("\uFEFF")
	writeRow(&b, csvHeader)
	for _, item := range items {
		deviceID, resolved := "", ""
		if item.DeviceID != nil {
			deviceID = strconv.FormatInt(*item.DeviceID, 10)
		}
		if item.ResolvedAt != nil {
			resolved = FormatTime(*item.ResolvedAt)
		}
		b.WriteString("\r\n")
		writeRow(&b, []string{
			strconv.FormatInt(item.ID, 10), item.Device, deviceID, item.Type, item.Severity, item.State,
			FormatTime(item.StartedAt), resolved, strconv.FormatInt(RoundSeconds(item.MsInRange), 10),
		})
	}
	return []byte(b.String())
}

// RoundSeconds es Math.round(ms / 1000) para valores no negativos.
func RoundSeconds(ms int64) int64 { return (ms + 500) / 1000 }

func writeRow(b *strings.Builder, fields []string) {
	for i, field := range fields {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(csvField(field))
	}
}

func csvField(value string) string {
	if value != "" && strings.ContainsRune("=+-@", rune(value[0])) {
		value = "'" + value
	}
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}
