package main

import (
	"bufio"
	"context"
	jt "encoding/json/jsontext"
	"io"
	"iter"
	"log/slog"
	"os"

	nm "github.com/takanoriyanagitani/go-zips2largests2meta"
	wj "github.com/takanoriyanagitani/go-zips2largests2meta/wtr/json/v2"
)

var gmx nm.GetMax = nm.GetMaxUncompressed
var zmx nm.ZipToMax = nm.ZipToMaxUncompressed
var enc wj.Encoder = wj.Encoder{Encoder: jt.NewEncoder(os.Stdout)}
var cns nm.MaxConsumer = enc.AsConsumer()

var prc nm.Processor = nm.Processor{
	GetMax:      gmx,
	ZipToMax:    zmx,
	MaxConsumer: cns,
}

var nsrc nm.NamesSource = func(_ context.Context) iter.Seq2[nm.ZipID, error] {
	return func(yield func(nm.ZipID, error) bool) {
		var rdr io.Reader = bufio.NewReader(os.Stdin)
		var scanner *bufio.Scanner = bufio.NewScanner(rdr)
		for scanner.Scan() {
			var line string = scanner.Text()
			if !yield(line, nil) {
				return
			}
		}
	}
}

func sub(ctx context.Context) error {
	return nsrc.ProcessFS(ctx, prc)
}

func main() {
	err := sub(context.Background())
	if nil != err {
		slog.Error("error got", "err", err)
	}
}
