package storage

import (
	"context"
	"encoding/json"
	"errors"

	"monitor-red/backend/internal/monitoring"
	"monitor-red/backend/internal/topology"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TopologyStore struct{ pool *pgxpool.Pool }

func NewTopologyStore(pool *pgxpool.Pool) *TopologyStore { return &TopologyStore{pool: pool} }

// Serializa las altas de enlaces para que dos altas simultáneas no pongan la
// misma interfaz en dos enlaces (una como extremo A y otra como B).
const linksLockKey = 39248102

const linkColumns = `id, descripcion, created_at, device_a_id, interface_a, external_a, device_b_id, interface_b, external_b`

type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func scanLink(row rowScanner) (topology.StoredLink, error) {
	var link topology.StoredLink
	a, b := &link.Endpoints[0], &link.Endpoints[1]
	err := row.Scan(&link.ID, &link.Description, &link.CreatedAt,
		&a.DeviceID, &a.Interface, &a.External, &b.DeviceID, &b.Interface, &b.External)
	return link, err
}

// La última muestra de cada dispositivo pedido. interfaces solo cuenta si es
// un arreglo: '{}' es el valor de una muestra que no las midió.
const latestObservationsQuery = `
SELECT d.id, m.sampled_at, CASE WHEN jsonb_typeof(m.interfaces)='array' THEN m.interfaces END
FROM devices d
JOIN LATERAL (
  SELECT sampled_at, interfaces FROM metric_samples
  WHERE device_id=d.id ORDER BY sampled_at DESC, id DESC LIMIT 1
) m ON true
WHERE d.id = ANY($1)`

func observations(ctx context.Context, q queryer, ids []int64) (map[int64]topology.Observation, error) {
	result := make(map[int64]topology.Observation)
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := q.Query(ctx, latestObservationsQuery, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var observation topology.Observation
		var raw []byte
		if err := rows.Scan(&id, &observation.SampledAt, &raw); err != nil {
			return nil, err
		}
		if raw != nil {
			observation.Interfaces = make([]monitoring.Interface, 0)
			if err := json.Unmarshal(raw, &observation.Interfaces); err != nil {
				return nil, err
			}
		}
		result[id] = observation
	}
	return result, rows.Err()
}

func (s *TopologyStore) Snapshot(ctx context.Context) ([]topology.Node, []topology.StoredLink, map[int64]topology.Observation, error) {
	// Una sola foto de la base: nodos, enlaces y muestras coherentes entre sí.
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, nil, nil, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `SELECT id, nombre, tipo, ip, estado FROM devices ORDER BY id`)
	if err != nil {
		return nil, nil, nil, err
	}
	nodes, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (topology.Node, error) {
		var node topology.Node
		err := row.Scan(&node.ID, &node.Name, &node.Type, &node.IP, &node.Status)
		return node, err
	})
	if err != nil {
		return nil, nil, nil, err
	}

	rows, err = tx.Query(ctx, `SELECT `+linkColumns+` FROM links ORDER BY id`)
	if err != nil {
		return nil, nil, nil, err
	}
	links, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (topology.StoredLink, error) { return scanLink(row) })
	if err != nil {
		return nil, nil, nil, err
	}

	ids := make([]int64, 0)
	seen := map[int64]bool{}
	for _, link := range links {
		for _, id := range topology.DeviceIDs(link.Endpoints) {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	latest, err := observations(ctx, tx, ids)
	if err != nil {
		return nil, nil, nil, err
	}
	return nodes, links, latest, tx.Commit(ctx)
}

func (s *TopologyStore) Create(ctx context.Context, input topology.Input) (topology.StoredLink, map[int64]topology.Observation, error) {
	endpoints, description, err := topology.Validate(input)
	if err != nil {
		return topology.StoredLink{}, nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return topology.StoredLink{}, nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, linksLockKey); err != nil {
		return topology.StoredLink{}, nil, err
	}
	for _, endpoint := range endpoints {
		if endpoint.DeviceID == nil {
			continue
		}
		// FOR SHARE impide que el dispositivo se borre antes de insertar.
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM devices WHERE id=$1 FOR SHARE)`, *endpoint.DeviceID).Scan(&exists); err != nil {
			return topology.StoredLink{}, nil, err
		}
		if !exists {
			return topology.StoredLink{}, nil, topology.ErrDeviceNotFound
		}
		var used bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM links
			WHERE (device_a_id=$1 AND interface_a=$2) OR (device_b_id=$1 AND interface_b=$2))`,
			*endpoint.DeviceID, *endpoint.Interface).Scan(&used); err != nil {
			return topology.StoredLink{}, nil, err
		}
		if used {
			return topology.StoredLink{}, nil, topology.ErrInterfaceInUse
		}
	}
	a, b := endpoints[0], endpoints[1]
	link, err := scanLink(tx.QueryRow(ctx, `INSERT INTO links
		(device_a_id, interface_a, external_a, device_b_id, interface_b, external_b, descripcion)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING `+linkColumns,
		a.DeviceID, a.Interface, a.External, b.DeviceID, b.Interface, b.External, description))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return topology.StoredLink{}, nil, topology.ErrInterfaceInUse
		}
		return topology.StoredLink{}, nil, err
	}
	observed, err := observations(ctx, tx, topology.DeviceIDs(link.Endpoints))
	if err != nil {
		return topology.StoredLink{}, nil, err
	}
	if err := appendAudit(ctx, tx, "enlace", "crear", link.ID, linkAuditDetail(link)); err != nil {
		return topology.StoredLink{}, nil, err
	}
	return link, observed, tx.Commit(ctx)
}

func (s *TopologyStore) Delete(ctx context.Context, id int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	link, err := scanLink(tx.QueryRow(ctx, `DELETE FROM links WHERE id=$1 RETURNING `+linkColumns, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return topology.ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := appendAudit(ctx, tx, "enlace", "eliminar", id, linkAuditDetail(link)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func linkAuditDetail(link topology.StoredLink) auditDetail {
	var endpoints [2]auditDetail
	for i, endpoint := range link.Endpoints {
		if endpoint.DeviceID == nil {
			endpoints[i] = auditDetail{"nombre": endpoint.External}
		} else {
			endpoints[i] = auditDetail{"deviceId": endpoint.DeviceID, "interfaz": endpoint.Interface}
		}
	}
	return auditDetail{"extremos": endpoints, "descripcion": link.Description}
}
