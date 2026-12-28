//go:build ios

package main

import "runtime/debug"

// Bound Go's heap inside the 50 MiB iOS PacketTunnel extension ceiling.
func installPlatform() {
	debug.SetMemoryLimit(16 << 20)
	debug.SetGCPercent(25)
}
