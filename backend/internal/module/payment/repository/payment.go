package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/durianpay/fullstack-boilerplate/internal/entity"
)

type ListParams struct {
	Sort   string
	Status string
	ID     string
}

type PaymentRepository interface {
	List(params ListParams) ([]entity.Payment, error)
}

type PaymentRepo struct {
	db *sql.DB
}

func NewPaymentRepo(db *sql.DB) *PaymentRepo {
	return &PaymentRepo{db: db}
}

func (r *PaymentRepo) List(params ListParams) ([]entity.Payment, error) {
	q := `SELECT id, merchant, status, amount, created_at FROM payments`
	var where []string
	var args []any
	if params.Status != "" {
		where = append(where, "status = ?")
		args = append(args, params.Status)
	}
	if params.ID != "" {
		where = append(where, "id = ?")
		args = append(args, params.ID)
	}
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}

	orderBy, err := buildOrderBy(params.Sort)
	if err != nil {
		return nil, err
	}
	q += " " + orderBy

	rows, err := r.db.Query(q, args...)
	if err != nil {
		return nil, entity.WrapError(err, entity.ErrorCodeInternal, "db error")
	}
	defer rows.Close()

	var out []entity.Payment
	for rows.Next() {
		var p entity.Payment
		var created string
		if err := rows.Scan(&p.ID, &p.Merchant, &p.Status, &p.Amount, &created); err != nil {
			return nil, entity.WrapError(err, entity.ErrorCodeInternal, "db error")
		}
		tm, err := time.Parse(time.RFC3339Nano, created)
		if err != nil {
			tm2, err2 := time.Parse("2006-01-02 15:04:05", created)
			if err2 == nil {
				tm = tm2
			} else {
				return nil, entity.WrapError(err, entity.ErrorCodeInternal, "invalid created_at")
			}
		}
		p.CreatedAt = tm
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, entity.WrapError(err, entity.ErrorCodeInternal, "db error")
	}
	return out, nil
}

func buildOrderBy(sort string) (string, error) {
	if strings.TrimSpace(sort) == "" {
		return "ORDER BY created_at DESC", nil
	}

	parts := strings.Split(sort, ",")
	var clauses []string
	for _, raw := range parts {
		f := strings.TrimSpace(raw)
		if f == "" {
			continue
		}
		dir := "ASC"
		col := f
		if strings.HasPrefix(f, "-") {
			dir = "DESC"
			col = strings.TrimPrefix(f, "-")
		}
		switch col {
		case "created_at", "amount":
			clauses = append(clauses, fmt.Sprintf("%s %s", col, dir))
		default:
			return "", entity.ErrorBadRequest("invalid sort field")
		}
	}
	if len(clauses) == 0 {
		return "ORDER BY created_at DESC", nil
	}
	return "ORDER BY " + strings.Join(clauses, ", "), nil
}
