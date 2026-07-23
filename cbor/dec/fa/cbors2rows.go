package cbordec

import (
	"errors"
	"io"
	"iter"

	fa "github.com/fxamacker/cbor/v2"
)

type Decoder struct{ *fa.Decoder }

func (d Decoder) ToRows() iter.Seq2[[]any, error] {
	return func(yield func([]any, error) bool) {
		var row []any
		for {
			err := d.Decoder.Decode(&row)
			if errors.Is(err, io.EOF) {
				return
			}

			if !yield(row, err) {
				return
			}
		}
	}
}

type DecodeMode struct{ fa.DecMode }

func (m DecodeMode) ToDecoder(rdr io.Reader) Decoder {
	return Decoder{Decoder: m.DecMode.NewDecoder(rdr)}
}

type DecodeOptions struct{ fa.DecOptions }

func (o DecodeOptions) IntegerToSignedOrFail() DecodeOptions {
	var old fa.DecOptions = o.DecOptions
	old.IntDec = fa.IntDecConvertSignedOrFail
	return DecodeOptions{DecOptions: old}
}

func (o DecodeOptions) ToDecodeMode() (DecodeMode, error) {
	dmod, err := o.DecOptions.DecMode()
	return DecodeMode{DecMode: dmod}, err
}
