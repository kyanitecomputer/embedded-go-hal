// Package reg provides memory-mapped register access primitives.
//
// The functions in this package are intended for bare-metal and embedded Go
// programs where numeric addresses refer to hardware registers. They do not
// allocate and do not use operating system services.
//
// Addresses are turned into pointers with unsafe.Add on a nil base rather than
// a uintptr to unsafe.Pointer conversion: they name device registers, not Go
// memory, which is what go vet's unsafeptr check cannot know.
package reg
