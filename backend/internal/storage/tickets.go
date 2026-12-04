package storage

import (
	"context"
	"errors"

	"monitor-red/backend/internal/tickets"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TicketStore struct{ pool *pgxpool.Pool }

func NewTicketStore(pool *pgxpool.Pool) *TicketStore { return &TicketStore{pool: pool} }

const ticketColumns = `t.id,t.titulo,t.descripcion,t.prioridad,t.estado,t.creado_por,
 creator.nombre,t.asignado_a,assignee.nombre,t.alert_id,t.created_at,t.updated_at`
const ticketJoins = `
LEFT JOIN users creator ON creator.id=t.creado_por
LEFT JOIN users assignee ON assignee.id=t.asignado_a`

func ticketError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return tickets.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "tickets_asignado_a_fkey" {
		return tickets.ErrAssigneeNotFound
	}
	return err
}

func scanTicket(row rowScanner) (tickets.Ticket, error) {
	var ticket tickets.Ticket
	err := row.Scan(&ticket.ID, &ticket.Title, &ticket.Description, &ticket.Priority, &ticket.State,
		&ticket.CreatorID, &ticket.CreatorName, &ticket.AssigneeID, &ticket.AssigneeName, &ticket.AlertID, &ticket.CreatedAt, &ticket.UpdatedAt)
	return ticket, ticketError(err)
}

func (s *TicketStore) List(ctx context.Context, query tickets.Query) ([]tickets.Ticket, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+ticketColumns+` FROM tickets t`+ticketJoins+`
WHERE ($1::text='' OR t.estado=$1) AND ($2::text='' OR t.prioridad=$2)
  AND ($3::bigint IS NULL OR t.asignado_a=$3) AND ($4::bigint IS NULL OR t.alert_id=$4)
  AND ($5::bigint IS NULL OR t.id<$5)
ORDER BY t.id DESC LIMIT $6`, query.State, query.Priority, query.AssigneeID, query.AlertID, query.Cursor, query.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]tickets.Ticket, 0)
	for rows.Next() {
		item, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *TicketStore) Get(ctx context.Context, id int64) (tickets.Ticket, error) {
	return scanTicket(s.pool.QueryRow(ctx, `SELECT `+ticketColumns+` FROM tickets t`+ticketJoins+` WHERE t.id=$1`, id))
}

func (s *TicketStore) Create(ctx context.Context, input tickets.Create, creator int64) (tickets.Ticket, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return tickets.Ticket{}, err
	}
	defer tx.Rollback(ctx)
	ticket, err := scanTicket(tx.QueryRow(ctx, `
WITH changed AS (
 INSERT INTO tickets(titulo,descripcion,prioridad,creado_por,asignado_a)
 VALUES($1,$2,COALESCE($3,'Media'),$4,$5) RETURNING *
)
SELECT `+ticketColumns+` FROM changed t`+ticketJoins, input.Title, input.Description, input.Priority, creator, input.AssigneeID))
	if err != nil {
		return tickets.Ticket{}, err
	}
	if ticket.AssigneeID != nil {
		if err := notifyTicketAssigned(ctx, tx, ticket.ID, *ticket.AssigneeID, creator); err != nil {
			return tickets.Ticket{}, err
		}
	}
	detail := auditDetail{"titulo": ticket.Title, "prioridad": ticket.Priority, "asignadoA": auditAssignee(ticket.AssigneeID)}
	if err := appendAudit(ctx, tx, "ticket", "crear", ticket.ID, detail); err != nil {
		return tickets.Ticket{}, err
	}
	return ticket, tx.Commit(ctx)
}

// Update compara los campos editables bajo bloqueo. Solo notifica una nueva asignación.
func (s *TicketStore) Update(ctx context.Context, id int64, changes tickets.Changes, actor int64) (tickets.Ticket, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return tickets.Ticket{}, err
	}
	defer tx.Rollback(ctx)
	var old tickets.Ticket
	if err := tx.QueryRow(ctx, `SELECT titulo,descripcion,prioridad,estado,asignado_a FROM tickets WHERE id=$1 FOR UPDATE`, id).
		Scan(&old.Title, &old.Description, &old.Priority, &old.State, &old.AssigneeID); err != nil {
		return tickets.Ticket{}, ticketError(err)
	}
	ticket, err := scanTicket(tx.QueryRow(ctx, `
WITH changed AS (
 UPDATE tickets SET titulo=COALESCE($2,titulo),descripcion=COALESCE($3,descripcion),
   prioridad=COALESCE($4,prioridad),estado=COALESCE($5,estado),
   asignado_a=CASE WHEN $6::boolean THEN $7::bigint ELSE asignado_a END,updated_at=now()
 WHERE id=$1 RETURNING *
)
SELECT `+ticketColumns+` FROM changed t`+ticketJoins, id, changes.Title, changes.Description, changes.Priority, changes.State, changes.Assignment.Present, changes.Assignment.ID))
	if err != nil {
		return tickets.Ticket{}, err
	}
	if assignee := ticket.AssigneeID; assignee != nil && (old.AssigneeID == nil || *old.AssigneeID != *assignee) {
		if err := notifyTicketAssigned(ctx, tx, ticket.ID, *assignee, actor); err != nil {
			return tickets.Ticket{}, err
		}
	}
	diff := diffAuditFields(ticketAuditFields(old), ticketAuditFields(ticket))
	if len(diff) > 0 {
		detail := auditDetail{"titulo": ticket.Title, "cambios": diff}
		if err := appendAudit(ctx, tx, "ticket", "editar", id, detail); err != nil {
			return tickets.Ticket{}, err
		}
	}
	return ticket, tx.Commit(ctx)
}

func auditAssignee(id *int64) any {
	if id == nil {
		return nil
	}
	return *id
}

func ticketAuditFields(ticket tickets.Ticket) auditDetail {
	return auditDetail{
		"titulo": ticket.Title, "descripcion": ticket.Description, "prioridad": ticket.Priority,
		"estado": ticket.State, "asignadoA": auditAssignee(ticket.AssigneeID),
	}
}

const commentColumns = `c.id,c.ticket_id,c.author_id,u.nombre,c.texto,c.created_at`

func (s *TicketStore) ListComments(ctx context.Context, id, cursor int64, limit int) ([]tickets.Comment, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tickets WHERE id=$1)`, id).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, tickets.ErrNotFound
	}
	rows, err := s.pool.Query(ctx, `SELECT `+commentColumns+`
FROM ticket_comments c LEFT JOIN users u ON u.id=c.author_id
WHERE c.ticket_id=$1 AND c.id>$2 ORDER BY c.id ASC LIMIT $3`, id, cursor, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]tickets.Comment, 0)
	for rows.Next() {
		item, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *TicketStore) AddComment(ctx context.Context, id, author int64, text string) (tickets.Comment, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return tickets.Comment{}, err
	}
	defer tx.Rollback(ctx)
	comment, err := scanComment(tx.QueryRow(ctx, `
WITH touched AS (
 UPDATE tickets SET updated_at=now() WHERE id=$1 RETURNING id
), inserted AS (
 INSERT INTO ticket_comments(ticket_id,author_id,texto)
 SELECT id,$2,$3 FROM touched RETURNING *
)
SELECT `+commentColumns+` FROM inserted c LEFT JOIN users u ON u.id=c.author_id`, id, author, text))
	if err != nil {
		return tickets.Comment{}, err
	}
	if err := appendAudit(ctx, tx, "ticket", "comentar", id, auditDetail{"comentarioId": comment.ID}); err != nil {
		return tickets.Comment{}, err
	}
	return comment, tx.Commit(ctx)
}

func scanComment(row rowScanner) (tickets.Comment, error) {
	var comment tickets.Comment
	err := row.Scan(&comment.ID, &comment.TicketID, &comment.AuthorID, &comment.AuthorName, &comment.Text, &comment.CreatedAt)
	return comment, ticketError(err)
}
