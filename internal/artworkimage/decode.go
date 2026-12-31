// Package artworkimage keeps artwork validation and thumbnail decoding in sync.
package artworkimage

/*
#cgo darwin,arm64 CFLAGS: -I/opt/homebrew/opt/jpeg-turbo/include
#cgo darwin,arm64 LDFLAGS: -L/opt/homebrew/opt/jpeg-turbo/lib
#cgo darwin,amd64 CFLAGS: -I/usr/local/opt/jpeg-turbo/include
#cgo darwin,amd64 LDFLAGS: -L/usr/local/opt/jpeg-turbo/lib
#cgo LDFLAGS: -lturbojpeg
#include <turbojpeg.h>
*/
import "C"

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"runtime"

	_ "golang.org/x/image/webp"
)

// DecodeConfig inspects the header without allocating a pixel buffer.
func DecodeConfig(data []byte) (image.Config, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if _, unsupported := errors.AsType[jpeg.UnsupportedError](err); unsupported {
		cfg, _, fallbackErr := turboJPEG(data, true)
		if fallbackErr != nil {
			return image.Config{}, fmt.Errorf("%w (fallback: %w)", err, fallbackErr)
		}
		return cfg, nil
	}
	return cfg, err
}

// Decode preserves the original format for the thumbnail encoder.
func Decode(data []byte) (image.Image, string, error) {
	img, format, err := image.Decode(bytes.NewReader(data))
	if _, unsupported := errors.AsType[jpeg.UnsupportedError](err); unsupported {
		_, img, fallbackErr := turboJPEG(data, false)
		if fallbackErr != nil {
			return nil, format, fmt.Errorf("%w (fallback: %w)", err, fallbackErr)
		}
		return img, format, nil
	}
	return img, format, err
}

func turboJPEG(data []byte, headerOnly bool) (image.Config, image.Image, error) {
	// The decompressor can retain a pointer into the input between calls.
	var pin runtime.Pinner
	pin.Pin(&data[0])
	defer pin.Unpin()

	handle := C.tj3Init(C.TJINIT_DECOMPRESS)
	if handle == nil {
		return image.Config{}, nil, errors.New("initialize TurboJPEG decoder")
	}
	defer C.tj3Destroy(handle)
	decodeError := func() error {
		return fmt.Errorf("TurboJPEG: %s", C.GoString(C.tj3GetErrorStr(handle)))
	}

	src, size := (*C.uchar)(&data[0]), C.size_t(len(data))
	if C.tj3Set(handle, C.TJPARAM_STOPONWARNING, 1) != 0 ||
		C.tj3Set(handle, C.TJPARAM_SCANLIMIT, 100) != 0 ||
		C.tj3DecompressHeader(handle, src, size) != 0 {
		return image.Config{}, nil, decodeError()
	}
	w := int(C.tj3Get(handle, C.TJPARAM_JPEGWIDTH))
	h := int(C.tj3Get(handle, C.TJPARAM_JPEGHEIGHT))
	// The compressed byte limit alone cannot bound the RGBA allocation.
	const maxPixels = 32 << 20 // 128 MiB of RGBA pixels
	if w <= 0 || h <= 0 || w > maxPixels/h {
		return image.Config{}, nil, fmt.Errorf("unsupported JPEG dimensions %dx%d", w, h)
	}
	cfg := image.Config{Width: w, Height: h, ColorModel: color.RGBAModel}
	if headerOnly {
		return cfg, nil, nil
	}

	// Packed RGBA supports unusual sampling factors that planar YUV cannot represent.
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	if C.tj3Decompress8(handle, src, size, (*C.uchar)(&img.Pix[0]), C.int(img.Stride), C.TJPF_RGBA) != 0 {
		return image.Config{}, nil, decodeError()
	}
	return cfg, img, nil
}
