package hdr2wtr

import (
	"context"
	jt "encoding/json/jsontext"
	j2 "encoding/json/v2"

	nm "github.com/takanoriyanagitani/go-zips2largests2meta"
)

type Encoder struct{ *jt.Encoder }

func (e Encoder) ConsumeMax(
	_ context.Context,
	mhi nm.MaxHeaderInfo,
) error {
	return j2.MarshalEncode(
		e.Encoder,
		mhi,
	)
}

func (e Encoder) AsConsumer() nm.MaxConsumer { return e.ConsumeMax }
