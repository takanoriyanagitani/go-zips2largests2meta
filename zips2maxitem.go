package zips2maxitem

import (
	"archive/zip"
	"cmp"
	"context"
	"errors"
	"iter"
	"os"
)

var (
	ErrNoInput error = errors.New("no zip header candidates found")
)

type ZipID = string

type MaxHeaderInfo struct {
	ZipID           `json:"zip_id"`
	*zip.FileHeader `json:"zip_file_header"`
}

func (i MaxHeaderInfo) IsEmpty() bool {
	return nil == i.FileHeader
}

func (i MaxHeaderInfo) EnsureNonEmpty() (MaxHeaderInfo, error) {
	switch i.IsEmpty() {
	case true:
		return i, ErrNoInput
	default:
		return i, nil
	}
}

type GetMax func(a, b MaxHeaderInfo) (MaxHeaderInfo, error)

type MaxIter iter.Seq2[MaxHeaderInfo, error]

func Fold[S, T any](
	ctx context.Context,
	init S,
	items iter.Seq2[T, error],
	reducer func(S, T, error) (S, error),
) (S, error) {
	var state S = init
	for item, err := range items {
		select {
		case <-ctx.Done():
			return state, ctx.Err()
		default:
		}

		state, err = reducer(state, item, err)
		if nil != err {
			return state, err
		}
	}
	return state, nil
}

type MaxConsumer func(context.Context, MaxHeaderInfo) error

func (i MaxIter) ToMax(ctx context.Context, gmx GetMax) (MaxHeaderInfo, error) {
	var empty MaxHeaderInfo

	mhi, err := Fold(
		ctx,
		empty,
		iter.Seq2[MaxHeaderInfo, error](i),
		func(
			state MaxHeaderInfo,
			next MaxHeaderInfo,
			err error,
		) (MaxHeaderInfo, error) {
			if state.IsEmpty() {
				return next, err
			}

			if nil != err {
				return state, err
			}

			return gmx(state, next)
		},
	)

	if mhi.IsEmpty() {
		return mhi, ErrNoInput
	}

	return mhi, err
}

type NamedZip struct {
	ZipID
	*zip.Reader
}

type ZipToMax func(NamedZip) (MaxHeaderInfo, error)

type MaxSource func(context.Context, ZipID) ([1]MaxHeaderInfo, error)

type NamesSource func(context.Context) iter.Seq2[ZipID, error]

type Processor struct {
	GetMax
	ZipToMax
	MaxConsumer
}

func (s NamesSource) ToHeaders(
	ctx context.Context,
	msrc MaxSource,
) MaxIter {
	return func(yield func(MaxHeaderInfo, error) bool) {
		var empty MaxHeaderInfo
		for zid, err := range s(ctx) {
			if nil != err {
				yield(empty, err)
				return
			}

			minf, err := msrc(ctx, zid)
			if errors.Is(err, ErrNoInput) {
				continue
			}

			if !yield(minf[0], err) {
				return
			}
		}
	}
}

func (s NamesSource) ToMaxFS(
	ctx context.Context,
	prc Processor,
) (MaxHeaderInfo, error) {
	var msrc MaxSource = prc.ZipToMax.AsFsMaxSource()
	var imax MaxIter = s.ToHeaders(ctx, msrc)
	return imax.ToMax(ctx, prc.GetMax)
}

func (s NamesSource) ProcessFS(
	ctx context.Context,
	prc Processor,
) error {
	mhi, err := s.ToMaxFS(ctx, prc)
	if nil != err {
		return err
	}

	return prc.MaxConsumer(ctx, mhi)
}

func (z ZipToMax) FsToHeaderInfo(
	_ context.Context,
	filename ZipID,
) ([1]MaxHeaderInfo, error) {
	var empty [1]MaxHeaderInfo
	file, err := os.Open(filename)
	if nil != err {
		return empty, err
	}
	defer file.Close()

	finfo, err := file.Stat()
	if nil != err {
		return empty, err
	}

	var size int64 = finfo.Size()

	zrdr, err := zip.NewReader(file, size)
	if nil != err {
		return empty, err
	}

	named := NamedZip{
		ZipID:  filename,
		Reader: zrdr,
	}

	mhi, err := z(named)
	if errors.Is(err, ErrNoInput) {
		return empty, nil
	}

	return [1]MaxHeaderInfo{mhi}, err
}

func (z ZipToMax) AsFsMaxSource() MaxSource { return z.FsToHeaderInfo }

type HeaderToOrd[O cmp.Ordered] func(*zip.FileHeader) O

func (h HeaderToOrd[O]) GetMaxInfo(a, b MaxHeaderInfo) (MaxHeaderInfo, error) {
	if a.IsEmpty() {
		return b.EnsureNonEmpty()
	}
	if b.IsEmpty() {
		return a.EnsureNonEmpty()
	}

	var aord O = h(a.FileHeader)
	var bord O = h(b.FileHeader)

	switch aord < bord {
	case true:
		return b, nil
	default:
		return a, nil
	}
}

func (h HeaderToOrd[O]) AsGetMax() GetMax { return h.GetMaxInfo }

func (h HeaderToOrd[O]) GetMaxHdr(a, b *zip.FileHeader) *zip.FileHeader {
	amhi := MaxHeaderInfo{ZipID: "", FileHeader: a}
	bmhi := MaxHeaderInfo{ZipID: "", FileHeader: b}
	mhi, err := h.GetMaxInfo(amhi, bmhi)
	if nil != err {
		return nil
	}

	return mhi.FileHeader
}

func (h HeaderToOrd[O]) FilesToMax(files []*zip.File) *zip.FileHeader {
	var mfh *zip.FileHeader
	for _, file := range files {
		mfh = h.GetMaxHdr(mfh, &file.FileHeader)
	}
	return mfh
}

func (h HeaderToOrd[O]) ToZipToMax() ZipToMax {
	return func(named NamedZip) (MaxHeaderInfo, error) {
		var files []*zip.File = named.Reader.File
		var mfh *zip.FileHeader = h.FilesToMax(files)
		mhi := MaxHeaderInfo{
			ZipID:      named.ZipID,
			FileHeader: mfh,
		}

		switch mhi.IsEmpty() {
		case true:
			return mhi, ErrNoInput
		default:
			return mhi, nil
		}
	}
}

func HdrToUncompressed(hdr *zip.FileHeader) uint64 {
	return hdr.UncompressedSize64
}

func HdrToCompressed(hdr *zip.FileHeader) uint64 {
	return hdr.CompressedSize64
}

var ZipToMaxUncompressed ZipToMax = HeaderToOrd[uint64](HdrToUncompressed).
	ToZipToMax()

var ZipToMaxCompressed ZipToMax = HeaderToOrd[uint64](HdrToCompressed).
	ToZipToMax()

var GetMaxUncompressed GetMax = HeaderToOrd[uint64](HdrToUncompressed).
	AsGetMax()

var GetMaxCompressed GetMax = HeaderToOrd[uint64](HdrToCompressed).
	AsGetMax()
