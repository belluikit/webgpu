//go:build js

package wgpu

import "syscall/js"

// The browser reports a loss through the device's lost promise. JavaScript
// keeps what it said, by device, so that Lost can ask at any time and nothing
// here holds on to a device.
var (
	watchDevice js.Value // (device, id): starts keeping its loss
	deviceLoss  js.Value // (device): {id, reason, message}, or undefined

	// onDeviceLost has the callbacks not told yet, by the id given to
	// watchDevice.
	onDeviceLost   = map[int]DeviceLostCallback{}
	lastLostDevice int
)

func init() {
	fns := js.Global().Call("eval", `(() => {
		const losses = new WeakMap();
		return [
			(device, id) => { device.lost.then(info => losses.set(device, {id, reason: info.reason, message: info.message})) },
			device => losses.get(device),
		];
	})()`)
	watchDevice, deviceLoss = fns.Index(0), fns.Index(1)
}

// watchLoss makes Lost hear of device's loss, and tell onLost.
func watchLoss(device js.Value, onLost DeviceLostCallback) {
	id := 0
	if onLost != nil {
		lastLostDevice++
		id = lastLostDevice
		onDeviceLost[id] = onLost
	}
	watchDevice.Invoke(device, id)
}

// Lost reports whether the device has been lost, why, and the browser's
// message. Nothing more can be done with a lost device, and the browser gives
// no error for trying: what is drawn with it just doesn't show.
//
// The browser tells of a loss between two of its tasks, so Lost is true only
// after the program has let it run. The descriptor's DeviceLostCallback, if
// any, is called once, by the first Lost that sees the loss, on its goroutine.
func (g *Device) Lost() (reason DeviceLostReason, message string, lost bool) {
	if g == nil {
		return 0, "", false
	}
	loss := deviceLoss.Invoke(g.jsValue)
	if loss.IsUndefined() {
		return 0, "", false
	}
	reason = DeviceLostReasonUnknown
	if loss.Get("reason").String() == "destroyed" {
		reason = DeviceLostReasonDestroyed
	}
	message = loss.Get("message").String()
	id := loss.Get("id").Int()
	if onLost := onDeviceLost[id]; onLost != nil {
		delete(onDeviceLost, id)
		onLost(reason, message)
	}
	return reason, message, true
}
