iwasi=./zips2largests2meta.wasm

wasm-opt \
	-Oz \
	-o opt.wasm \
	--enable-sign-ext \
	--enable-mutable-globals \
	--enable-nontrapping-float-to-int \
	--enable-simd \
	--enable-bulk-memory \
	--enable-tail-call \
	--enable-reference-types \
	--enable-relaxed-simd \
	--enable-extended-const \
	--enable-fp16 \
	"${iwasi}"
