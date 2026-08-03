package rows2wtr

import (
	"context"
	"io"

	fa "github.com/fxamacker/cbor/v2"
	rc "github.com/takanoriyanagitani/go-pgrows2rawbytes2cbors"
)

type Encoder struct{ *fa.Encoder }

func (e Encoder) WriteRow(raw rc.RawRow) error {
	return e.Encoder.Encode(raw)
}

func (e Encoder) ToRawWriter() rc.RawWriter {
	return func(ctx context.Context, rows rc.RawRows) error {
		for raw, err := range rows {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			if nil != err {
				return err
			}

			eerr := e.WriteRow(raw)
			if nil != eerr {
				return eerr
			}
		}
		return nil
	}
}

func WtrToRawWriter(wtr io.Writer) rc.RawWriter {
	return Encoder{Encoder: fa.NewEncoder(wtr)}.ToRawWriter()
}
