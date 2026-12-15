package storage

import (
	"context"
	"errors"
	"reflect"

	"monitor-red/backend/internal/audit"
	"monitor-red/backend/internal/auth"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditStore struct{ pool *pgxpool.Pool }

func NewAuditStore(pool *pgxpool.Pool) *AuditStore { return &AuditStore{pool: pool} }

func (s *AuditStore) List(ctx context.Context, query audit.Query) ([]audit.Entry, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id,user_id,user_name,accion,recurso,recurso_id,detalle,created_at
FROM audit_log
WHERE ($1::bigint IS NULL OR user_id=$1)
  AND ($2::text='' OR recurso=$2)
  AND ($3::bigint IS NULL OR recurso_id=$3)
  AND ($4::bigint IS NULL OR id<$4)
ORDER BY id DESC LIMIT $5`, query.UserID, query.Resource, query.ResourceID, query.Cursor, query.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]audit.Entry, 0)
	for rows.Next() {
		var entry audit.Entry
		if err := rows.Scan(&entry.ID, &entry.UserID, &entry.UserName, &entry.Action,
			&entry.Resource, &entry.ResourceID, &entry.Detail, &entry.CreatedAt); err != nil {
			return nil, err
		}
		entry.CreatedAt = entry.CreatedAt.UTC()
		items = append(items, entry)
	}
	return items, rows.Err()
}

type auditDetail map[string]any

type auditChange struct {
	Before any `json:"antes"`
	After  any `json:"despues"`
}

// diffAuditFields compares explicitly selected fields, including role lists (or nil).
func diffAuditFields(before, after auditDetail) map[string]auditChange {
	changes := make(map[string]auditChange)
	for field := range after {
		if !reflect.DeepEqual(before[field], after[field]) {
			changes[field] = auditChange{Before: before[field], After: after[field]}
		}
	}
	return changes
}

func (s *UserStore) RecordLogin(ctx context.Context, user auth.User) error {
	ctx = audit.WithActor(ctx, audit.Actor{ID: user.ID, Name: user.Name})
	return appendAudit(ctx, s.pool, "usuario", "login", user.ID, auditDetail{"rol": user.Role})
}

type auditExecutor interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func appendAudit(ctx context.Context, tx auditExecutor, resource, operation string, id int64, detail auditDetail) error {
	actor, ok := audit.ActorFromContext(ctx)
	if !ok {
		return nil // Escritura interna sin sesión; para registrarla usa audit.Sistema.
	}
	_, err := tx.Exec(ctx, `INSERT INTO audit_log(user_id,user_name,accion,recurso,recurso_id,detalle)
VALUES ($1,$2,$3,$4,$5,$6::jsonb)`, actor.ID, actor.Name, resource+"."+operation, resource, id, detail)
	if err != nil {
		return errors.New("no se pudo registrar la auditoría")
	}
	return nil
}
