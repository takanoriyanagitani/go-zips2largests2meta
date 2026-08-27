#!/bin/sh

outname=./zips2largests2meta.wasm
mainpat=./cmd/zips2largests2meta/main.go

build_std() {
	GOOS=wasip1 GOARCH=wasm go \
		build \
		-o "${outname}" \
		-ldflags="-s -w" \
		"${mainpat}"
}

build_tiny() {
	tinygo \
		build \
		-o "${outname}" \
		-target=wasip1 \
		-opt=z \
		-no-debug \
		"${mainpat}"
}

build_std
#build_tiny
