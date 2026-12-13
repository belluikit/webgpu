//go:build !js

package wgpu

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDeviceExtras pins what a descriptor hands wgpu-native. A library that
// ignores the hints gives no error, so only this shows they were passed.
func TestDeviceExtras(t *testing.T) {
	assert.Nil(t, newDeviceExtras(&DeviceDescriptor{Label: "plain"}), "nothing asked for")

	extras := newDeviceExtras(&DeviceDescriptor{MemoryHints: MemoryHintsMemoryUsage})
	require.NotNil(t, extras)
	defer freeDeviceExtras(extras)
	assert.EqualValues(t, 0x00030001, extras.chain.sType, "WGPUSType_DeviceExtras")
	assert.EqualValues(t, 2, extras.memoryHints, "WGPUMemoryHints_MemoryUsage")
	assert.Nil(t, extras.tracePath.data)

	manual := newDeviceExtras(&DeviceDescriptor{
		TracePath:                              "trace",
		MemoryHints:                            MemoryHintsManual,
		SuballocatedDeviceMemoryBlockSizeStart: 8 << 20,
		SuballocatedDeviceMemoryBlockSizeEnd:   64 << 20,
	})
	require.NotNil(t, manual)
	defer freeDeviceExtras(manual)
	assert.EqualValues(t, 3, manual.memoryHints, "WGPUMemoryHints_Manual")
	assert.EqualValues(t, 8<<20, manual.suballocatedDeviceMemoryBlockSizeStart)
	assert.EqualValues(t, 64<<20, manual.suballocatedDeviceMemoryBlockSizeEnd)
	assert.NotNil(t, manual.tracePath.data, "both at once")
}

// TestRequestDeviceWithMemoryHints: every platform's library takes the hints,
// those that ignore them too.
func TestRequestDeviceWithMemoryHints(t *testing.T) {
	instance := CreateInstance(nil)
	defer instance.Release()
	adapter, err := instance.RequestAdapter(nil)
	require.NoError(t, err)
	defer adapter.Release()

	for _, hints := range []MemoryHints{MemoryHintsUndefined, MemoryHintsPerformance, MemoryHintsMemoryUsage, MemoryHintsManual} {
		device, err := adapter.RequestDevice(&DeviceDescriptor{
			MemoryHints:                            hints,
			SuballocatedDeviceMemoryBlockSizeStart: 8 << 20,
			SuballocatedDeviceMemoryBlockSizeEnd:   64 << 20,
		})
		require.NoError(t, err, "hints %v", hints)
		buffer, err := device.TryCreateBuffer(&BufferDescriptor{Size: 1 << 20, Usage: BufferUsageCopyDst})
		require.NoError(t, err, "hints %v", hints)
		buffer.Release()
		device.Release()
	}
}
