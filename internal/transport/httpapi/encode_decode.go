package httpapi

import (
	"encoding/json"
	"io"
)

// decode deserializes JSON data into a value of type T.
func decode[T any](r io.Reader, maxSize int) (T, error) {
	var v T
	decoder := json.NewDecoder(io.LimitReader(r, int64(maxSize)))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(&v)
	return v, err
}

// encode serializes a value of type T into JSON and writes it to the provided writer.
func encode[T any](v T, w io.Writer) error {
	return json.NewEncoder(w).Encode(v)
}
