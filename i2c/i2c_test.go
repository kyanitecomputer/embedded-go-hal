// SPDX-License-Identifier: Apache-2.0 OR MIT
// Copyright (c) The Kyanite Authors

package i2c

import (
	"bytes"
	"errors"
	"testing"
)

type recordingBus struct {
	addr uint16
	ops  []Operation
	err  error
}

func (b *recordingBus) Transaction(addr uint16, ops []Operation) error {
	b.addr, b.ops = addr, ops
	return b.err
}

type writingBus struct {
	recordingBus
	wrote []byte
}

func (b *writingBus) Write(addr uint16, buf []byte) error {
	b.addr, b.wrote = addr, buf
	return nil
}

func TestAsWriter(t *testing.T) {
	plain := &recordingBus{err: ErrNACK}
	err := AsWriter(plain).Write(0x1D, []byte{1, 2})
	if !errors.Is(err, ErrNACK) {
		t.Errorf("Write error = %v, want ErrNACK", err)
	}
	if plain.addr != 0x1D || len(plain.ops) != 1 || !bytes.Equal(plain.ops[0].Write, []byte{1, 2}) || plain.ops[0].Read != nil {
		t.Errorf("adapter issued addr %#x ops %+v", plain.addr, plain.ops)
	}

	native := &writingBus{}
	w := AsWriter(native)
	if w != Writer(native) {
		t.Error("AsWriter wrapped a Bus that implements Writer")
	}
	if err := w.Write(0x20, []byte{3}); err != nil || native.addr != 0x20 || native.ops != nil {
		t.Errorf("native Write: %v, addr %#x, ops %+v", err, native.addr, native.ops)
	}
}
