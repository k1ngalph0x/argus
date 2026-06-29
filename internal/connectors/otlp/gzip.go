package otlp

import (
	"bytes"
	"compress/gzip"
	"io"
)

func gunzipImpl(b []byte) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return io.ReadAll(zr)
}