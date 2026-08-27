#!/bin/bash

wasi="zips2largests2meta.wasm"

sampled="./sample.d"
zname1="${sampled}/input1.zip"
zname2="${sampled}/input2.zip"

genzip() {
	echo creating a sample zip file...

	mkdir -p "${sampled}"

	echo fl1 >"${sampled}/z1file1.txt"
	echo file2 >"${sampled}/z1file2.txt"
	echo f3 >"${sampled}/z1file3.txt"
	find "${sampled}" -type f -name 'z1*.txt' | zip -0 -@ -T -v -o "${zname1}"

	echo ziifl1 >"${sampled}/z2file1.txt"
	echo ziifile2 >"${sampled}/z2file2.txt"
	echo ziif3 >"${sampled}/z2file3.txt"
	find "${sampled}" -type f -name 'z2*.txt' | zip -0 -@ -T -v -o "${zname2}"

}

test -f "${zname1}" || genzip
test -f "${zname2}" || genzip

find \
	"${sampled}" \
	-type f \
	-name '*.zip' |
	sed \
		-n \
		-e 's,^..sample.d,,' \
		-e 's,^,/guest.d,' \
		-e p |
	wasmtime \
		run \
		--dir "${sampled}::/guest.d" \
		"${wasi}" |
	jq
