package mod

import (
	"bytes"
	"testing"
)

func TestU16BE(t *testing.T) {
	r := &reader{data: []byte{0x12, 0x34, 0xAB, 0xCD, 0x00, 0x01, 0x02, 0x03}}

	if got, want := r.u16be(), 0x1234; got != want {
		t.Fatalf("u16be() = %#x, want %#x", got, want)
	}
	if got, want := r.u32be(), 0xABCD0001; got != want {
		t.Fatalf("u32be() = %#x, want %#x", got, want)
	}
	if got, want := r.u8(), 0x02; got != want {
		t.Fatalf("u8() = %#x, want %#x", got, want)
	}

	r.seek(2)
	if got, want := r.u16be(), 0xABCD; got != want {
		t.Fatalf("u16be() after seek = %#x, want %#x", got, want)
	}
}

func TestBounds(t *testing.T) {
	r := &reader{data: []byte{0x12, 0x34}}

	if got, want := r.remaining(), 2; got != want {
		t.Fatalf("remaining() = %d, want %d", got, want)
	}
	if !r.require(2) {
		t.Fatal("require(2) = false, want true")
	}
	if r.require(3) {
		t.Fatal("require(3) = true, want false")
	}
	if r.require(-1) {
		t.Fatal("require(-1) = true, want false")
	}

	if got, want := r.u16be(), 0x1234; got != want {
		t.Fatalf("u16be() = %#x, want %#x", got, want)
	}
	if got := r.remaining(); got != 0 {
		t.Fatalf("remaining() = %d, want 0", got)
	}
	if r.require(1) {
		t.Fatal("require(1) at end = true, want false")
	}
	if got := r.u8(); got != 0 {
		t.Fatalf("u8() at end = %d, want 0", got)
	}
	if got := r.bytes(1); got != nil {
		t.Fatalf("bytes(1) at end = %v, want nil", got)
	}

	r.seek(10)
	if got := r.remaining(); got != 0 {
		t.Fatalf("remaining() past end = %d, want 0", got)
	}
	if r.require(1) {
		t.Fatal("require(1) past end = true, want false")
	}

	r.seek(0)
	if got, want := r.bytes(2), []byte{0x12, 0x34}; !bytes.Equal(got, want) {
		t.Fatalf("bytes(2) = %v, want %v", got, want)
	}
	if got := r.bytes(1); got != nil {
		t.Fatalf("bytes(1) after full read = %v, want nil", got)
	}
}
