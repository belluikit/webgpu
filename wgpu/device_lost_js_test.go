//go:build js

package wgpu

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestDevice asks for a device as a browser gives it, without a GPU. lose
// makes the browser take it away.
func newTestDevice(t *testing.T, descriptor *DeviceDescriptor) (device *Device, lose func(reason, message string)) {
	t.Helper()
	made := js.Global().Call("eval", `(() => {
		let lose;
		const device = {lost: new Promise(r => lose = r)};
		return {adapter: {requestDevice: async () => device}, lose: (reason, message) => lose({reason, message})};
	})()`)
	device, err := (&Adapter{jsValue: made.Get("adapter")}).RequestDevice(descriptor)
	require.NoError(t, err)
	return device, func(reason, message string) {
		made.Call("lose", reason, message)
		time.Sleep(time.Millisecond) // lets the browser tell of it
	}
}

func TestDeviceLost(t *testing.T) {
	var told []string
	device, lose := newTestDevice(t, &DeviceDescriptor{
		DeviceLostCallback: func(reason DeviceLostReason, message string) {
			told = append(told, reason.String()+": "+message)
		},
	})
	other, _ := newTestDevice(t, nil)
	_, _, lost := device.Lost()
	assert.False(t, lost, "a new device")

	lose("unknown", "the driver was reset")
	assert.Empty(t, told, "only Lost tells")
	for range 2 {
		reason, message, lost := device.Lost()
		assert.True(t, lost)
		assert.Equal(t, DeviceLostReasonUnknown, reason)
		assert.Equal(t, "the driver was reset", message)
	}
	assert.Equal(t, []string{DeviceLostReasonUnknown.String() + ": the driver was reset"}, told, "the callback runs once")

	_, _, lost = other.Lost()
	assert.False(t, lost, "another device")
}

func TestDeviceLostWithoutCallback(t *testing.T) {
	device, lose := newTestDevice(t, nil)
	lose("destroyed", "")
	reason, _, lost := device.Lost()
	assert.True(t, lost)
	assert.Equal(t, DeviceLostReasonDestroyed, reason)
}
