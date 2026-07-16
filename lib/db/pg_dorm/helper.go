package pg_dorm

import (
	"context"
	"database/sql"
	"math"
	"time"

	"github.com/dionisius77/dorm"
	"github.com/dionisius77/dorm/orm"
	"github.com/google/uuid"
)

type Pagination struct {
	Page        int64       `json:"page"`
	PageSize    int64       `json:"page_size"`
	TotalRows   int64       `json:"total_rows"`
	TotalPages  int64       `json:"total_pages"`
	HasNextPage bool        `json:"has_next_page"`
	HasPrevPage bool        `json:"has_prev_page"`
	Data        interface{} `json:"data"`
}

// NewPagination builds a Pagination metadata struct from pre-calculated values.
// It does NOT execute any query.
// When to use: you already have totalRows from your own COUNT query.
func NewPagination(totalRows int64, page, pageSize int64) *Pagination {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	totalPages := int64(math.Ceil(float64(totalRows) / float64(pageSize)))
	return &Pagination{
		Page:        page,
		PageSize:    pageSize,
		TotalRows:   totalRows,
		TotalPages:  totalPages,
		HasNextPage: page < totalPages,
		HasPrevPage: page > 1,
	}
}

// Paginate runs COUNT + LIMIT/OFFSET + Find in one call.
// It uses Model(model).Count() then .Find(out).
// When to use: simple single-table queries with a GORM model.
func Paginate(ctx context.Context, dbQuery *dorm.DB, model interface{}, page, pageSize int64, out interface{}, opts ...orm.QueryOption) (*Pagination, error) {
	page, pageSize = clampPage(page, pageSize)

	var totalRows int64
	totalRows, err := dbQuery.WithContext(ctx).Count(model)
	if err != nil {
		return nil, err
	}

	offset := (page - 1) * pageSize
	opts = append(opts, orm.Offset(int(offset)))
	opts = append(opts, orm.Limit(int(page)))
	err = dbQuery.WithContext(ctx).
		Find(
			out,
			opts...,
		)

	p := NewPagination(totalRows, page, pageSize)
	p.Data = out
	return p, nil
}

func clampPage(page, pageSize int64) (int64, int64) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	return page, pageSize
}

func PtrStr(ns sql.NullString) *string {
	if ns.Valid {
		return &ns.String
	}
	return nil
}

func PtrF64(nf sql.NullFloat64) *float64 {
	if nf.Valid {
		return &nf.Float64
	}
	return nil
}

func PtrTime(nt sql.NullTime) *time.Time {
	if nt.Valid {
		return &nt.Time
	}
	return nil
}

func NewUUIDv4() uuid.UUID { return uuid.New() }
