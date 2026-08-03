package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strconv"

	p2 "github.com/jackc/pgx/v5/pgxpool"
	rc "github.com/takanoriyanagitani/go-pgrows2rawbytes2cbors"
	qj "github.com/takanoriyanagitani/go-pgrows2rawbytes2cbors/io/net/db/pg/query2raws/jc"
	rf "github.com/takanoriyanagitani/go-pgrows2rawbytes2cbors/io/wtr/cbor/raw2wtr/fa"
)

var irdr io.Reader = os.Stdin

var squerysizmax string = os.Getenv("ENV_QUERY_SIZE_MAX")

func sub(ctx context.Context) error {
	slog.Info("setting up", "ENV_QUERY_SIZE_MAX", squerysizmax)

	iquerysizmax, err := strconv.Atoi(squerysizmax)
	if nil != err {
		return err
	}

	pool, err := p2.New(ctx, "")
	if nil != err {
		return err
	}
	pgp := qj.PgPool{Pool: pool}
	defer pgp.Close()

	var rsrc rc.RawSource = pgp.ToRawSource()

	slog.Info("initialized", "query size max", iquerysizmax)

	var bwtr *bufio.Writer = bufio.NewWriter(os.Stdout)
	var rwtr rc.RawWriter = rf.WtrToRawWriter(bwtr)
	qrdr := rc.QueryReader{Reader: irdr}
	var qsrc rc.QuerySource = qrdr.ToQuerySource(int64(iquerysizmax))
	return errors.Join(
		qsrc.RowsToWriter(
			ctx,
			rsrc,
			rwtr,
		),
		bwtr.Flush(),
	)
}

func main() {
	err := sub(context.Background())
	if nil != err {
		slog.Error("error got", "err", err)
	}
}
