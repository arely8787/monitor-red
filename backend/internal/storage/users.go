package storage

import (
	"context"
	"errors"

	"monitor-red/backend/internal/auth"
	"monitor-red/backend/internal/whatsapp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserStore struct{ pool *pgxpool.Pool }

func NewUserStore(pool *pgxpool.Pool) *UserStore { return &UserStore{pool: pool} }

const userColumns = "id, email, nombre, rol, active, created_at, session_version, telefono_whatsapp, whatsapp_activo"

func scanUser(row rowScanner) (auth.User, error) {
	var user auth.User
	err := row.Scan(&user.ID, &user.Email, &user.Name, &user.Role, &user.Active, &user.CreatedAt, &user.Version, &user.Phone, &user.WhatsApp)
	user.CreatedAt = user.CreatedAt.UTC()
	return user, userError(err)
}

func userError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
		return auth.ErrDuplicateEmail
	}
	if errors.As(err, &pgErr) && pgErr.Code == "23514" && pgErr.ConstraintName == "users_whatsapp_activo_requiere_telefono" {
		return auth.ErrWhatsAppPhone
	}
	return err
}

func (s *UserStore) FindLogin(ctx context.Context, email string) (auth.User, string, error) {
	var user auth.User
	var hash string
	err := s.pool.QueryRow(ctx, "SELECT "+userColumns+", password_hash FROM users WHERE lower(email)=$1 AND (SELECT count(*) FROM users WHERE lower(email)=$1)=1", email).
		Scan(&user.ID, &user.Email, &user.Name, &user.Role, &user.Active, &user.CreatedAt, &user.Version, &user.Phone, &user.WhatsApp, &hash)
	user.CreatedAt = user.CreatedAt.UTC()
	return user, hash, userError(err)
}

func (s *UserStore) Get(ctx context.Context, id int64) (auth.User, error) {
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE id=$1", id))
}

func (s *UserStore) List(ctx context.Context, after int64, limit int) ([]auth.User, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+userColumns+" FROM users WHERE id>$1 ORDER BY id LIMIT $2", after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]auth.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

// Serialize account changes so concurrent requests cannot remove the last active admin
// or register addresses that differ only in case.
func (s *UserStore) changeUsers(ctx context.Context, change func(pgx.Tx) (auth.User, error)) (auth.User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return auth.User{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(39248101)"); err != nil {
		return auth.User{}, err
	}
	user, err := change(tx)
	if err != nil {
		return auth.User{}, err
	}
	return user, tx.Commit(ctx)
}

func checkEmail(ctx context.Context, tx pgx.Tx, email string, exceptID int64) error {
	var exists bool
	err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE lower(email)=$1 AND id<>$2)", email, exceptID).Scan(&exists)
	if err == nil && exists {
		return auth.ErrDuplicateEmail
	}
	return err
}

func (s *UserStore) Create(ctx context.Context, user auth.User, hash string, bootstrap bool) (auth.User, error) {
	return s.changeUsers(ctx, func(tx pgx.Tx) (auth.User, error) {
		if bootstrap {
			var exists bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE rol='admin')").Scan(&exists); err != nil {
				return auth.User{}, err
			}
			if exists {
				return auth.User{}, auth.ErrAdminExists
			}
		}
		if err := checkEmail(ctx, tx, user.Email, 0); err != nil {
			return auth.User{}, err
		}
		created, err := scanUser(tx.QueryRow(ctx, "INSERT INTO users(email,nombre,rol,password_hash,telefono_whatsapp,whatsapp_activo) VALUES($1,$2,$3,$4,$5,$6) RETURNING "+userColumns,
			user.Email, user.Name, user.Role, hash, user.Phone, user.WhatsApp))
		if err != nil || bootstrap {
			return created, err
		}
		return created, appendAudit(ctx, tx, "usuario", "crear", created.ID, maskPhone(userAuditFields(created)))
	})
}

func (s *UserStore) Update(ctx context.Context, id int64, changes auth.Changes, hash *string) (auth.User, error) {
	return s.changeUsers(ctx, func(tx pgx.Tx) (auth.User, error) {
		old, err := scanUser(tx.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE id=$1 FOR UPDATE", id))
		if err != nil {
			return auth.User{}, err
		}
		if changes.Email != nil && *changes.Email != old.Email {
			if err := checkEmail(ctx, tx, *changes.Email, id); err != nil {
				return auth.User{}, err
			}
		}
		if old.Active && old.Role == auth.Admin &&
			((changes.Role != nil && *changes.Role != auth.Admin) || (changes.Active != nil && !*changes.Active)) {
			var another bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id<>$1 AND rol='admin' AND active)", id).Scan(&another); err != nil {
				return auth.User{}, err
			}
			if !another {
				return auth.User{}, auth.ErrLastAdmin
			}
		}
		updated, err := scanUser(tx.QueryRow(ctx, `UPDATE users SET
			email=COALESCE($2,email), nombre=COALESCE($3,nombre), rol=COALESCE($4,rol),
			active=COALESCE($5,active), password_hash=COALESCE($6,password_hash),
			telefono_whatsapp=COALESCE($7,telefono_whatsapp), whatsapp_activo=COALESCE($8,whatsapp_activo),
			session_version=session_version+CASE WHEN
				email IS DISTINCT FROM COALESCE($2,email) OR rol IS DISTINCT FROM COALESCE($4,rol)
				OR active IS DISTINCT FROM COALESCE($5,active) OR $6 IS NOT NULL THEN 1 ELSE 0 END
			WHERE id=$1 RETURNING `+userColumns, id, changes.Email, changes.Name, changes.Role, changes.Active, hash,
			changes.Phone, changes.WhatsApp))
		if err != nil {
			return auth.User{}, err
		}
		if hash != nil {
			return updated, appendAudit(ctx, tx, "usuario", "cambiar_password", id, auditDetail{"email": updated.Email})
		}
		diff := diffAuditFields(userAuditFields(old), userAuditFields(updated))
		if len(diff) == 0 {
			return updated, nil
		}
		if change, ok := diff[auditPhoneField]; ok {
			diff[auditPhoneField] = auditChange{Before: maskedPhone(change.Before), After: maskedPhone(change.After)}
		}
		return updated, appendAudit(ctx, tx, "usuario", "editar", id, auditDetail{"email": updated.Email, "cambios": diff})
	})
}

const auditPhoneField = "telefonoWhatsapp"

// userAuditFields compara el teléfono completo; maskPhone y maskedPhone lo
// ocultan antes de escribirlo en la bitácora.
func userAuditFields(user auth.User) auditDetail {
	var phone any
	if user.Phone != nil {
		phone = *user.Phone
	}
	return auditDetail{"email": user.Email, "nombre": user.Name, "rol": user.Role, "activo": user.Active,
		auditPhoneField: phone, "whatsappActivo": user.WhatsApp}
}

func maskPhone(detail auditDetail) auditDetail {
	detail[auditPhoneField] = maskedPhone(detail[auditPhoneField])
	return detail
}

func maskedPhone(value any) any {
	if phone, ok := value.(string); ok {
		return whatsapp.Enmascarar(phone)
	}
	return value
}
