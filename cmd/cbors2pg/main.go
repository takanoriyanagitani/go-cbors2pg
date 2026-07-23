package main

import (
	"bufio"
	"context"
	"io"
	"iter"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	cp "github.com/takanoriyanagitani/go-cbors2pg"
	df "github.com/takanoriyanagitani/go-cbors2pg/cbor/dec/fa"
)

var columns []string = strings.Split(
	os.Getenv("TARGET_COLUMN_NAMES"),
	",",
)

var rawConvModes cp.ConvModesRaw = cp.ConvModesRaw(strings.Split(
	os.Getenv("CONV_INFO"),
	",",
))

var convMap cp.ConvMap = cp.ConvMapDefault

var colname2converter cp.ColNameToConverter = rawConvModes.
	ToColnameToConverter(convMap)

var colix2converter cp.ColIndexToConverter = colname2converter.
	ToColIxToConv(columns)

var targetTable pgx.Identifier = pgx.Identifier(strings.SplitN(
	os.Getenv("COPY_TARGET_SCHEMA_TABLE"),
	",",
	2,
))

var rdr io.Reader = bufio.NewReader(os.Stdin)

var dopts df.DecodeOptions = df.
	DecodeOptions{}.
	IntegerToSignedOrFail()

//nolint:funlen
func sub(ctx context.Context) error {
	dmod, err := dopts.ToDecodeMode()
	if nil != err {
		return err
	}

	var dec df.Decoder = dmod.ToDecoder(rdr)

	var rows iter.Seq2[[]any, error] = dec.ToRows()

	next, stop := iter.Pull2(rows)
	defer stop()

	var nxtf func() ([]any, error) = func() ([]any, error) {
		anyrow, rerr, hasRow := next()
		if !hasRow {
			return nil, nil
		}

		if nil != rerr {
			return nil, rerr
		}

		var converted iter.Seq2[any, error] = func(
			yield func(any, error) bool,
		) {
			for ix, anycol := range anyrow {
				var conv cp.AnyToAny = colix2converter.GetByColIx(ix)
				converted, cerr := conv(anycol)
				if !yield(converted, cerr) {
					return
				}
			}
		}

		var convertedArr []any = make([]any, 0, len(anyrow))
		for conv, err := range converted {
			if nil != err {
				return nil, err
			}

			convertedArr = append(convertedArr, conv)
		}

		return convertedArr, nil
	}

	var cfsrc pgx.CopyFromSource = pgx.CopyFromFunc(nxtf)

	conn, err := pgx.Connect(ctx, "")
	if nil != err {
		return err
	}
	defer conn.Close(ctx)

	copyCnt, err := conn.CopyFrom(ctx, targetTable, columns, cfsrc)
	if nil != err {
		return err
	}

	log.Printf("copied: %v\n", copyCnt)

	return nil
}

func main() {
	err := sub(context.Background())
	if nil != err {
		log.Printf("%v\n", err)
	}
}
