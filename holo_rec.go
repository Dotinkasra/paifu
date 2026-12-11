package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"slices"
)

const holoExpandedLimit = 32 << 20

type packExt struct {
	code byte
	data []byte
}

type packReader struct {
	data  []byte
	items int
}

func (r *packReader) take(n int) ([]byte, error) {
	if n < 0 || n > len(r.data) {
		return nil, fmt.Errorf("truncated MessagePack")
	}
	b := r.data[:n]
	r.data = r.data[n:]
	return b, nil
}
func (r *packReader) number(n int) (uint64, error) {
	b, err := r.take(n)
	if err != nil {
		return 0, err
	}
	var v uint64
	for _, x := range b {
		v = v<<8 | uint64(x)
	}
	return v, nil
}
func (r *packReader) read(depth int) (any, error) {
	r.items++
	if depth > 64 || r.items > 500000 {
		return nil, fmt.Errorf("MessagePack nesting or item limit exceeded")
	}
	tag, err := r.number(1)
	if err != nil {
		return nil, err
	}
	switch {
	case tag < 128:
		return int(tag), nil
	case tag >= 224:
		return int(int8(tag)), nil
	case tag >= 160 && tag < 192:
		b, e := r.take(int(tag & 31))
		return string(b), e
	case tag >= 144 && tag < 160:
		return r.collection(int(tag&15), false, depth)
	case tag >= 128 && tag < 144:
		return r.collection(int(tag&15), true, depth)
	}
	t := byte(tag)
	switch t {
	case 0xc0:
		return nil, nil
	case 0xc2, 0xc3:
		return t == 0xc3, nil
	case 0xca:
		v, e := r.number(4)
		return float64(math.Float32frombits(uint32(v))), e
	case 0xcb:
		v, e := r.number(8)
		return math.Float64frombits(v), e
	case 0xcc, 0xcd, 0xce, 0xcf, 0xd0, 0xd1, 0xd2, 0xd3:
		width := 1 << ((t - 0xcc) % 4)
		v, e := r.number(int(width))
		if t >= 0xd0 {
			return int(int64(v<<(64-width*8)) >> (64 - width*8)), e
		}
		if v > math.MaxInt {
			return v, e
		}
		return int(v), e
	}
	var width, n int
	switch t {
	case 0xc4, 0xc5, 0xc6:
		width = 1 << (t - 0xc4)
	case 0xc7, 0xc8, 0xc9:
		width = 1 << (t - 0xc7)
	case 0xd4, 0xd5, 0xd6, 0xd7, 0xd8:
		n = 1 << (t - 0xd4)
	case 0xd9, 0xda, 0xdb:
		width = 1 << (t - 0xd9)
	case 0xdc, 0xdd:
		width = 2 << (t - 0xdc)
	case 0xde, 0xdf:
		width = 2 << (t - 0xde)
	default:
		return nil, fmt.Errorf("unsupported MessagePack tag 0x%x", t)
	}
	if width != 0 {
		length, e := r.number(width)
		if e != nil {
			return nil, e
		}
		n = int(length)
	}
	switch {
	case t >= 0xdc:
		return r.collection(n, t >= 0xde, depth)
	case t >= 0xd9:
		b, e := r.take(n)
		return string(b), e
	case t >= 0xd4 || (t >= 0xc7 && t <= 0xc9):
		code, e := r.number(1)
		if e != nil {
			return nil, e
		}
		b, e := r.take(n)
		return packExt{byte(code), b}, e
	default:
		return r.take(n)
	}
}
func (r *packReader) collection(n int, mapping bool, depth int) (any, error) {
	if n > 500000-r.items || n > len(r.data) {
		return nil, fmt.Errorf("invalid MessagePack collection length")
	}
	if mapping {
		out := make(map[string]any, n)
		for i := 0; i < n; i++ {
			k, e := r.read(depth + 1)
			if e != nil {
				return nil, e
			}
			v, e := r.read(depth + 1)
			if e != nil {
				return nil, e
			}
			if name, ok := k.(string); ok {
				out[name] = v
			}
		}
		return out, nil
	}
	out := make([]any, n)
	for i := range out {
		v, e := r.read(depth + 1)
		if e != nil {
			return nil, e
		}
		out[i] = v
	}
	return out, nil
}

func holoUnpack(data []byte) (any, error) {
	r := packReader{data: data}
	value, err := r.read(0)
	if err != nil {
		return nil, err
	}
	if len(r.data) != 0 {
		return nil, fmt.Errorf("trailing MessagePack bytes")
	}
	var expanded []byte
	switch v := value.(type) {
	case packExt:
		header := packReader{data: v.data}
		first, e := header.read(0)
		if e != nil {
			return nil, e
		}
		switch v.code {
		case 99:
			n, ok := first.(int)
			if !ok {
				return nil, fmt.Errorf("invalid LZ4 size")
			}
			expanded, err = holoLZ4(nil, header.data, n)
		case 98:
			lengths, ok := first.([]any)
			if !ok {
				return nil, fmt.Errorf("invalid LZ4 block lengths")
			}
			for _, length := range lengths {
				block, e := header.read(0)
				if e != nil {
					return nil, e
				}
				n, ok := length.(int)
				b, bin := block.([]byte)
				if !ok || !bin {
					return nil, fmt.Errorf("invalid LZ4 block")
				}
				expanded, err = holoLZ4(expanded, b, n)
				if err != nil {
					return nil, err
				}
			}
			if len(header.data) != 0 {
				return nil, fmt.Errorf("trailing LZ4 block data")
			}
		default:
			return nil, fmt.Errorf("unknown replay extension %d", v.code)
		}
	case []any:
		if len(v) == 0 {
			return value, nil
		}
		header, ok := v[0].(packExt)
		if !ok || header.code != 98 {
			return value, nil
		}
		lengths := packReader{data: header.data}
		for _, block := range v[1:] {
			length, e := lengths.read(0)
			if e != nil {
				return nil, e
			}
			n, ok := length.(int)
			b, bin := block.([]byte)
			if !ok || !bin {
				return nil, fmt.Errorf("invalid LZ4 block")
			}
			expanded, err = holoLZ4(expanded, b, n)
			if err != nil {
				return nil, err
			}
		}
		if len(lengths.data) != 0 {
			return nil, fmt.Errorf("trailing LZ4 block lengths")
		}
	default:
		return value, nil
	}
	if err != nil {
		return nil, err
	}
	r = packReader{data: expanded}
	value, err = r.read(0)
	if err == nil && len(r.data) != 0 {
		return nil, fmt.Errorf("trailing decompressed data")
	}
	return value, err
}

func holoLZ4(dst, src []byte, size int) ([]byte, error) {
	if size < 0 || size > holoExpandedLimit-len(dst) {
		return nil, fmt.Errorf("LZ4 output exceeds limit")
	}
	start, end := len(dst), len(dst)+size
	dst = slices.Grow(dst, size)
	length := func(n int) int {
		if n != 15 {
			return n
		}
		for len(src) > 0 {
			x := int(src[0])
			src = src[1:]
			n += x
			if x != 255 {
				return n
			}
		}
		return -1
	}
	for len(src) > 0 {
		token := src[0]
		src = src[1:]
		n := length(int(token >> 4))
		if n < 0 || n > len(src) || n > end-len(dst) {
			return nil, fmt.Errorf("invalid LZ4 literals")
		}
		dst = append(dst, src[:n]...)
		src = src[n:]
		if len(src) == 0 {
			break
		}
		if len(src) < 2 {
			return nil, fmt.Errorf("truncated LZ4 match")
		}
		offset := int(binary.LittleEndian.Uint16(src))
		src = src[2:]
		n = length(int(token & 15))
		if n < 0 || n+4 > end-len(dst) || offset == 0 || offset > len(dst)-start {
			return nil, fmt.Errorf("invalid LZ4 match")
		}
		for i := 0; i < n+4; i++ {
			dst = append(dst, dst[len(dst)-offset])
		}
	}
	if len(dst) != end {
		return nil, fmt.Errorf("incorrect LZ4 uncompressed size")
	}
	return dst, nil
}
