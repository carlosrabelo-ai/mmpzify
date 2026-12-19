package mod

import "encoding/binary"

type reader struct {
	data []byte
	pos  int
}

func (r *reader) remaining() int {
	if r.pos < 0 || r.pos >= len(r.data) {
		return 0
	}
	return len(r.data) - r.pos
}

func (r *reader) require(n int) bool {
	return n >= 0 && r.pos >= 0 && r.pos <= len(r.data) && n <= len(r.data)-r.pos
}

func (r *reader) u8() int {
	if !r.require(1) {
		return 0
	}
	value := int(r.data[r.pos])
	r.pos++
	return value
}

func (r *reader) u16be() int {
	if !r.require(2) {
		return 0
	}
	value := int(binary.BigEndian.Uint16(r.data[r.pos:]))
	r.pos += 2
	return value
}

func (r *reader) u32be() int {
	if !r.require(4) {
		return 0
	}
	value := int(binary.BigEndian.Uint32(r.data[r.pos:]))
	r.pos += 4
	return value
}

func (r *reader) bytes(n int) []byte {
	if !r.require(n) {
		return nil
	}
	value := r.data[r.pos : r.pos+n]
	r.pos += n
	return value
}

func (r *reader) seek(offset int) {
	if offset < 0 {
		offset = 0
	}
	r.pos = offset
}
