package row2raw2cbor

import (
	"context"
	"io"
	"iter"
	"strings"
)

type RawRow [][]byte

type RawRows iter.Seq2[RawRow, error]

type RawWriter func(context.Context, RawRows) error

type Query string

type RawSource func(context.Context, Query) RawRows

func (r RawSource) QueryToWriter(
	ctx context.Context,
	query Query,
	wtr RawWriter,
) error {
	var rows RawRows = r(ctx, query)
	return wtr(ctx, rows)
}

type QuerySource func(context.Context) (Query, error)

func (q QuerySource) RowsToWriter(
	ctx context.Context,
	q2r RawSource,
	wtr RawWriter,
) error {
	query, err := q(ctx)
	if nil != err {
		return err
	}
	return q2r.QueryToWriter(ctx, query, wtr)
}

type QueryReader struct{ io.Reader }

func (r QueryReader) ToQuerySource(limit int64) QuerySource {
	return func(_ context.Context) (Query, error) {
		var buf strings.Builder
		lmtd := &io.LimitedReader{R: r.Reader, N: limit}
		_, err := io.Copy(&buf, lmtd)
		return Query(buf.String()), err
	}
}
