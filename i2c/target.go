// SPDX-License-Identifier: Apache-2.0 OR MIT
// Copyright (c) The Kyanite Authors

package i2c

import "context"

// TargetReceiver receives write transfers that another controller addresses
// to this one, which then acts as a target (formerly "slave").
//
// The method uses only built-in and standard library types, so protocol
// packages outside this module can declare the same interface without
// importing it.
type TargetReceiver interface {
	// Receive blocks until a write transfer addressed to one of the
	// controller's target addresses has ended with a stop or repeated start,
	// or until ctx is done. It copies the bytes that followed the address
	// byte into buf and returns their number and the 7- or 10-bit address
	// the transfer was addressed to.
	//
	// If the transfer was longer than buf, the bytes that fit are copied and
	// Receive returns ErrOverflow. When ctx is done, it returns ctx.Err().
	Receive(ctx context.Context, buf []byte) (n int, addr uint16, err error)
}

// Target is an I2C controller that also operates in target mode.
//
// Transfers that arrive while no Receive call is waiting are queued by the
// implementation up to its capacity; once that is full, it should NACK new
// transfers, from the first data byte on, so that the sender retries rather
// than losing them silently. Read requests from other controllers are not
// covered by this interface; implementations answer them with 0xFF bytes or
// do not acknowledge them. A controller in target mode remains usable as a
// Bus controller.
type Target interface {
	TargetReceiver

	// Listen makes the controller acknowledge addr as one of its own target
	// addresses and receive write transfers to it. It returns an error if
	// addr is invalid or the controller cannot respond to another address.
	Listen(addr uint16) error
}
