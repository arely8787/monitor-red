// Package dashboard arma el resumen del tablero: equipos por estado, alertas
// abiertas y la serie de disponibilidad agregada.
package dashboard

import (
	"context"
	"errors"
	"math"
	"time"

	// Incluye la base de zonas horarias en el binario: la imagen del contenedor
	// puede no traer /usr/share/zoneinfo.
	_ "time/tzdata"
)

// Zona en la que se cortan los intervalos (medianoche local de México).
const timeZone = "America/Mexico_City"

var ErrInvalidPeriod = errors.New("periodo debe ser dia, semana o mes")

type Period struct {
	Name      string
	StepHours int
	Points    int
}

var periods = map[string]Period{
	"dia":    {Name: "dia", StepHours: 1, Points: 24},
	"semana": {Name: "semana", StepHours: 6, Points: 28},
	"mes":    {Name: "mes", StepHours: 24, Points: 30},
}

func ParsePeriod(value string) (Period, error) {
	if value == "" {
		value = "dia"
	}
	period, ok := periods[value]
	if !ok {
		return Period{}, ErrInvalidPeriod
	}
	return period, nil
}

func location() *time.Location {
	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		// No ocurre con time/tzdata incluido; se deja por seguridad.
		panic("zona horaria no disponible: " + err.Error())
	}
	return loc
}

var mexico = location()

// Window devuelve los inicios de los Points intervalos (del más antiguo al más
// reciente) y el final del último. Los cortes siguen el reloj de México: horas
// en punto, múltiplos de 6 h desde medianoche o medianoche local. El último
// intervalo es el que contiene a now. Las fechas se devuelven en UTC.
func Window(period Period, now time.Time) (starts []time.Time, end time.Time) {
	local := now.In(mexico)
	baseHour := local.Hour() / period.StepHours * period.StepHours
	at := func(k int) time.Time {
		// time.Date normaliza horas fuera de rango y respeta el reloj local.
		return time.Date(local.Year(), local.Month(), local.Day(), baseHour+k*period.StepHours, 0, 0, 0, mexico).UTC()
	}
	starts = make([]time.Time, period.Points)
	for i := range starts {
		starts[i] = at(i - period.Points + 1)
	}
	return starts, at(1)
}

type Devices struct {
	Total       int `json:"total"`
	Online      int `json:"online"`
	Warning     int `json:"warning"`
	Offline     int `json:"offline"`
	Desconocido int `json:"desconocido"`
}

// Count suma un estado persistido; los estados desconocidos para el tablero
// solo cuentan en el total.
func (d *Devices) Count(state string, n int) {
	d.Total += n
	switch state {
	case "online":
		d.Online += n
	case "warning":
		d.Warning += n
	case "offline":
		d.Offline += n
	case "desconocido":
		d.Desconocido += n
	}
}

type Availability struct {
	Value   *float64 `json:"valor"`
	Samples int      `json:"muestras"`
}

type Point struct {
	T time.Time `json:"t"`
	Availability
}

type Summary struct {
	Period          string       `json:"periodo"`
	From            time.Time    `json:"desde"`
	Until           time.Time    `json:"hasta"`
	IntervalSeconds int          `json:"intervaloSegundos"`
	Devices         Devices      `json:"equipos"`
	OpenAlerts      int          `json:"alertasAbiertas"`
	Availability    Availability `json:"disponibilidad"`
	Series          []Point      `json:"serie"`
}

// Bucket son las muestras determinadas (available no nulo) de un intervalo.
type Bucket struct {
	Available int
	Measured  int
}

type Snapshot struct {
	Devices    Devices
	OpenAlerts int
	// Buckets tiene la misma longitud que los inicios de Window.
	Buckets []Bucket
}

type Repository interface {
	Snapshot(ctx context.Context, starts []time.Time, end time.Time) (Snapshot, error)
}

func percent(available, measured int) *float64 {
	if measured == 0 {
		return nil
	}
	value := math.Round(float64(available)/float64(measured)*10000) / 100
	return &value
}

// Build arma la respuesta a partir de la ventana y lo leído de la base.
func Build(period Period, starts []time.Time, end time.Time, snapshot Snapshot) Summary {
	summary := Summary{
		Period:          period.Name,
		From:            starts[0],
		Until:           end,
		IntervalSeconds: period.StepHours * 3600,
		Devices:         snapshot.Devices,
		OpenAlerts:      snapshot.OpenAlerts,
		Series:          make([]Point, len(starts)),
	}
	var available, measured int
	for i, start := range starts {
		var bucket Bucket
		if i < len(snapshot.Buckets) {
			bucket = snapshot.Buckets[i]
		}
		available += bucket.Available
		measured += bucket.Measured
		summary.Series[i] = Point{T: start, Availability: Availability{Value: percent(bucket.Available, bucket.Measured), Samples: bucket.Measured}}
	}
	summary.Availability = Availability{Value: percent(available, measured), Samples: measured}
	return summary
}
