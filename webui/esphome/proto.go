package esphome

import (
	"encoding/binary"
	"errors"
	"math"
	"strconv"
)

// The API uses Protocol Buffers. A small reader is enough for these few fields.

var errProto = errors.New("damaged message")

// eachField calls f for every field: numbers in z, text and bytes in d.
func eachField(b []byte, f func(nr int, z uint64, d []byte)) error {
	for len(b) > 0 {
		k, n := binary.Uvarint(b)
		if n <= 0 {
			return errProto
		}
		b = b[n:]
		nr := int(k >> 3)
		switch k & 7 {
		case 0:
			z, n := binary.Uvarint(b)
			if n <= 0 {
				return errProto
			}
			b = b[n:]
			f(nr, z, nil)
		case 1:
			if len(b) < 8 {
				return errProto
			}
			f(nr, binary.LittleEndian.Uint64(b), nil)
			b = b[8:]
		case 2:
			l, n := binary.Uvarint(b)
			if n <= 0 || l > uint64(len(b)-n) {
				return errProto
			}
			f(nr, 0, b[n:n+int(l)])
			b = b[n+int(l):]
		case 5:
			if len(b) < 4 {
				return errProto
			}
			f(nr, uint64(binary.LittleEndian.Uint32(b)), nil)
			b = b[4:]
		default:
			return errProto
		}
	}
	return nil
}

func appendString(b []byte, nr int, s string) []byte {
	b = binary.AppendUvarint(b, uint64(nr)<<3|2)
	b = binary.AppendUvarint(b, uint64(len(s)))
	return append(b, s...)
}

func appendVarint(b []byte, nr int, z uint64) []byte {
	b = binary.AppendUvarint(b, uint64(nr)<<3)
	return binary.AppendUvarint(b, z)
}

// toFloat converts the 32-bit value without rounding noise (58.1 instead of 58.099998).
func toFloat(u uint32) float64 {
	f := math.Float32frombits(u)
	if f != f || math.IsInf(float64(f), 0) {
		return math.NaN()
	}
	d, _ := strconv.ParseFloat(strconv.FormatFloat(float64(f), 'g', -1, 32), 64)
	return d
}
