package sql2raws

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	p2 "github.com/jackc/pgx/v5/pgxpool"
	rc "github.com/takanoriyanagitani/go-pgrows2rawbytes2cbors"
)

type Rows struct{ pgx.Rows }

func (r Rows) Close() error {
	r.Rows.Close()
	return r.Rows.Err()
}

func (r Rows) RawValues() rc.RawRow { return r.Rows.RawValues() }

func (r Rows) ToRawRows() rc.RawRows {
	return func(yield func(rc.RawRow, error) bool) {
		var err error = nil
		var stop bool = false
		defer func() {
			err = r.Close()
			if nil == err {
				return
			}

			if !stop {
				yield(nil, err)
				return
			}

			slog.Error("error on closing rows", "err", err)
		}()

		for r.Rows.Next() {
			var raws [][]byte = r.Rows.RawValues()
			if !yield(raws, nil) {
				stop = true
				return
			}
		}
	}
}

type PgPool struct{ *p2.Pool }

func (p PgPool) Close() { p.Pool.Close() }

func (p PgPool) ToRawSource() rc.RawSource {
	return func(ctx context.Context, query rc.Query) rc.RawRows {
		var sql string = string(query)
		prows, err := p.Pool.Query(ctx, sql)
		if nil != err {
			return func(yield func(rc.RawRow, error) bool) {
				yield(nil, err)
			}
		}
		rows := Rows{Rows: prows}
		return rows.ToRawRows()
	}
}
