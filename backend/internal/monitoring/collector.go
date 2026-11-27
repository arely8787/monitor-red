package monitoring

import (
	"context"
	"time"
)

// Collector is implemented by protocol adapters. Nil measurements are unavailable.
type Collector interface {
	Collect(context.Context, Endpoint) (Sample, error)
}

type Endpoint struct {
	DeviceID int64
	Host     string
}

type Sample struct {
	ObservedAt    time.Time
	Available     *bool
	CPUPercent    *float64
	MemoryPercent *float64
	Interfaces    []InterfaceSample
}

type InterfaceSample struct {
	ID                string
	Operational       *bool
	ReceivedOctets    *uint64
	TransmittedOctets *uint64
}
