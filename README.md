# embedded-go-hal

Go interfaces for the hardware on a board: a pin, an I2C bus, a flash chip. A driver written
against them works on every chip that implements them. It is the idea of Rust's
[embedded-hal](https://github.com/rust-embedded/embedded-hal), for Go. There are no
dependencies, and it works on bare metal as well as on a host.

> **Experimental.** Expect breaking changes.

```go
// ReadTemp works with any I2C controller, or with a fake one in a test.
func ReadTemp(bus i2c.Bus, addr uint16) (int8, error) {
	var buf [1]byte
	err := bus.Transaction(addr, []i2c.Operation{{Write: []byte{0x00}}, {Read: buf[:]}})
	return int8(buf[0]), err
}
```

```sh
go get src.kyanite.computer/embedded-go-hal
```

[aspeed-go](https://github.com/kyanitecomputer/aspeed-go) implements them for ASPEED chips.

## Packages

| Package | Purpose |
| ------- | ------- |
| `adc` | Analog-to-digital converter channels and reference voltage reporting |
| `block` | Logical block devices compatible with `io.ReaderAt` / `io.WriterAt` |
| `can` | CAN 2.0 frame identifiers, validation, receive, and transmit |
| `clock` | Clock sources, configurable sources, and clock gates |
| `dac` | Digital-to-analog converter channels and reference voltage reporting |
| `digital` | GPIO-style input, output, toggle, state, and edge-wait |
| `display` | Framebuffer, display mode, flush, rectangular flush, scanout control |
| `dma` | DMA buffers, cache maintenance, and DMA allocator |
| `flash` | Raw NOR/NAND geometry and NOR access via `io.ReaderAt` / `io.WriterAt` |
| `i2c` | Addressed I2C transactions, single writes, and target-mode reception of write transfers |
| `interrupt` | IRQ identifiers, handler registration, control, and waiting |
| `mdio` | Ethernet PHY management bus |
| `netdev` | L2 Ethernet frame device |
| `pwm` | PWM channel control |
| `reg` | MMIO register access primitives |
| `reset` | Reset lines and reset sequences |
| `rng` | Random source compatible with `io.Reader` |
| `serial` | Byte-oriented serial port compatible with `io` |
| `spi` | SPI bus, device, and transaction |
| `timer` | Delays, context-aware delays, counters, and alarms |
| `usb` | USB device/host controller, endpoint, and setup packet |
| `watchdog` | Watchdog start/feed/stop |

Interfaces we are thinking about: PCIe, SD/eMMC, I3C, 1-Wire, RTC, fans, mailboxes, crypto
accelerators, pin multiplexing, power domains, DMA engines, IOMMU and sensors.

## Contributing

The [contributing guide](https://github.com/kyanitecomputer/.github/blob/main/CONTRIBUTING.md) applies to all Kyanite repositories.
Working with an LLM? [AGENTS.md](AGENTS.md) is written for it, and
[Using LLMs](https://github.com/kyanitecomputer/.github/blob/main/CONTRIBUTING.md#using-llms) has the
rules. Please report vulnerabilities [in private](https://github.com/kyanitecomputer/.github/blob/main/SECURITY.md).

## License

[Apache-2.0](LICENSE-APACHE) or [MIT](LICENSE-MIT), at your option.
