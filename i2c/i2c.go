package i2c

import "errors"

// Errors that implementations should return, possibly wrapped, so that
// callers can tell bus conditions apart and apply protocol retry rules.
var (
	// ErrNACK reports that the addressed device did not acknowledge its
	// address or a data byte.
	ErrNACK = errors.New("i2c: not acknowledged")

	// ErrArbitrationLost reports that another controller won arbitration for
	// the bus during the transaction.
	ErrArbitrationLost = errors.New("i2c: arbitration lost")

	// ErrOverflow reports that a received transfer did not fit the buffer
	// passed to TargetReceiver.Receive.
	ErrOverflow = errors.New("i2c: received transfer larger than buffer")
)

// Operation describes one I2C transaction segment.
//
// Exactly one of Read or Write should be non-empty. Adjacent operations of the
// same direction may be combined by an implementation. Direction changes within
// one transaction use a repeated start and the transaction ends with a stop.
type Operation struct {
	Read  []byte
	Write []byte
}

// Bus performs I2C transactions with addressed devices.
type Bus interface {
	// Transaction executes operations against addr.
	Transaction(addr uint16, ops []Operation) error
}

// Read reads len(buf) bytes from addr.
func Read(bus Bus, addr uint16, buf []byte) error {
	return bus.Transaction(addr, []Operation{{Read: buf}})
}

// Write writes buf to addr.
func Write(bus Bus, addr uint16, buf []byte) error {
	return bus.Transaction(addr, []Operation{{Write: buf}})
}

// WriteRead writes w to addr, then reads into r with a repeated start.
func WriteRead(bus Bus, addr uint16, w, r []byte) error {
	return bus.Transaction(addr, []Operation{{Write: w}, {Read: r}})
}

// Writer performs single write transactions. Protocols that only ever write,
// such as SMBus block writes carrying MCTP packets, can depend on Writer
// alone; it uses only built-in types, so packages outside this module can
// declare the same interface without importing it.
type Writer interface {
	// Write writes buf to addr in one transaction ending with a stop.
	Write(addr uint16, buf []byte) error
}

// AsWriter returns bus as a Writer: bus itself if it implements Writer,
// otherwise an adapter that calls Write(bus, addr, buf).
func AsWriter(bus Bus) Writer {
	if w, ok := bus.(Writer); ok {
		return w
	}
	return busWriter{bus}
}

type busWriter struct{ bus Bus }

func (w busWriter) Write(addr uint16, buf []byte) error { return Write(w.bus, addr, buf) }
