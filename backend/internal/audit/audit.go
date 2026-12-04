// Package audit defines the historical actor and the read-only audit API.
package audit

import (
	"context"
	"encoding/json"
	"time"
)

type Actor struct {
	ID   int64
	Name string
}

type actorKey struct{}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, actor)
}

func ActorFromContext(ctx context.Context) (Actor, bool) {
	actor, ok := ctx.Value(actorKey{}).(Actor)
	return actor, ok
}

type Entry struct {
	ID         int64           `json:"id"`
	UserID     int64           `json:"usuarioId"`
	UserName   string          `json:"usuarioNombre"`
	Action     string          `json:"accion"`
	Resource   string          `json:"recurso"`
	ResourceID int64           `json:"recursoId"`
	Detail     json.RawMessage `json:"detalle"`
	CreatedAt  time.Time       `json:"createdAt"`
}

type Query struct {
	UserID     *int64
	Resource   string
	ResourceID *int64
	Cursor     *int64
	Limit      int
}

type Repository interface {
	List(context.Context, Query) ([]Entry, error)
}
