//go:build !js

package wgpu

/*

#include <stdlib.h>
#include <wgpu.h>

#include "device_lost.h"

extern void gowebgpu_request_device_callback_c(WGPURequestDeviceStatus status, WGPUDevice device, char const *message, void *userdata);

*/
import "C"
import (
	"errors"
	"sync"
	"unsafe"
)

func (g *Adapter) GetFeatures() []FeatureName {
	var supportedFeatures C.WGPUSupportedFeatures
	C.wgpuAdapterGetFeatures(g.ref, (*C.WGPUSupportedFeatures)(unsafe.Pointer(&supportedFeatures)))
	defer free(supportedFeatures.features)

	features := make([]FeatureName, supportedFeatures.featureCount)

	for i := range int(supportedFeatures.featureCount) {
		offset := uintptr(i) * sizeOf[C.WGPUFeatureName]()
		features[i] = FeatureName(*(*C.WGPUFeatureName)(unsafe.Pointer(uintptr(unsafe.Pointer(supportedFeatures.features)) + offset)))
	}

	return features
}

func (g *Adapter) GetLimits() Limits {
	var limits C.WGPULimits

	nativeLimits := callocOne[C.WGPUNativeLimits]()
	defer free(nativeLimits)
	nativeLimits.chain.sType = C.WGPUSType_NativeLimits
	limits.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(nativeLimits))

	C.wgpuAdapterGetLimits(g.ref, &limits)

	return Limits{
		MaxTextureDimension1D:                     uint32(limits.maxTextureDimension1D),
		MaxTextureDimension2D:                     uint32(limits.maxTextureDimension2D),
		MaxTextureDimension3D:                     uint32(limits.maxTextureDimension3D),
		MaxTextureArrayLayers:                     uint32(limits.maxTextureArrayLayers),
		MaxBindGroups:                             uint32(limits.maxBindGroups),
		MaxBindingsPerBindGroup:                   uint32(limits.maxBindingsPerBindGroup),
		MaxDynamicUniformBuffersPerPipelineLayout: uint32(limits.maxDynamicUniformBuffersPerPipelineLayout),
		MaxDynamicStorageBuffersPerPipelineLayout: uint32(limits.maxDynamicStorageBuffersPerPipelineLayout),
		MaxSampledTexturesPerShaderStage:          uint32(limits.maxSampledTexturesPerShaderStage),
		MaxSamplersPerShaderStage:                 uint32(limits.maxSamplersPerShaderStage),
		MaxStorageBuffersPerShaderStage:           uint32(limits.maxStorageBuffersPerShaderStage),
		MaxStorageTexturesPerShaderStage:          uint32(limits.maxStorageTexturesPerShaderStage),
		MaxUniformBuffersPerShaderStage:           uint32(limits.maxUniformBuffersPerShaderStage),
		MaxUniformBufferBindingSize:               uint64(limits.maxUniformBufferBindingSize),
		MaxStorageBufferBindingSize:               uint64(limits.maxStorageBufferBindingSize),
		MinUniformBufferOffsetAlignment:           uint32(limits.minUniformBufferOffsetAlignment),
		MinStorageBufferOffsetAlignment:           uint32(limits.minStorageBufferOffsetAlignment),
		MaxVertexBuffers:                          uint32(limits.maxVertexBuffers),
		MaxBufferSize:                             uint64(limits.maxBufferSize),
		MaxVertexAttributes:                       uint32(limits.maxVertexAttributes),
		MaxVertexBufferArrayStride:                uint32(limits.maxVertexBufferArrayStride),
		MaxInterStageShaderVariables:              uint32(limits.maxInterStageShaderVariables),
		MaxColorAttachments:                       uint32(limits.maxColorAttachments),
		MaxColorAttachmentBytesPerSample:          uint32(limits.maxColorAttachmentBytesPerSample),
		MaxComputeWorkgroupStorageSize:            uint32(limits.maxComputeWorkgroupStorageSize),
		MaxComputeInvocationsPerWorkgroup:         uint32(limits.maxComputeInvocationsPerWorkgroup),
		MaxComputeWorkgroupSizeX:                  uint32(limits.maxComputeWorkgroupSizeX),
		MaxComputeWorkgroupSizeY:                  uint32(limits.maxComputeWorkgroupSizeY),
		MaxComputeWorkgroupSizeZ:                  uint32(limits.maxComputeWorkgroupSizeZ),
		MaxComputeWorkgroupsPerDimension:          uint32(limits.maxComputeWorkgroupsPerDimension),
		MaxImmediateSize:                          uint32(limits.maxImmediateSize),

		MaxNonSamplerBindings: uint32(nativeLimits.maxNonSamplerBindings),
	}
}

func (g *Adapter) GetInfo() AdapterInfo {
	var info C.WGPUAdapterInfo

	C.wgpuAdapterGetInfo(g.ref, &info)

	return AdapterInfo{
		Vendor:       C.GoStringN(info.vendor.data, C.int(info.vendor.length)),
		Architecture: C.GoStringN(info.architecture.data, C.int(info.architecture.length)),
		Device:       C.GoStringN(info.device.data, C.int(info.device.length)),
		Description:  C.GoStringN(info.description.data, C.int(info.description.length)),
		AdapterType:  AdapterType(info.adapterType),
		BackendType:  BackendType(info.backendType),
		VendorId:     uint32(info.vendorID),
		DeviceId:     uint32(info.deviceID),
	}
}

func (g *Adapter) HasFeature(feature FeatureName) bool {
	hasFeature := C.wgpuAdapterHasFeature(g.ref, C.WGPUFeatureName(feature))
	return goBool(hasFeature)
}

type requestDeviceCb func(status RequestDeviceStatus, device *Device, message string)

//export gowebgpu_request_device_callback_go
func gowebgpu_request_device_callback_go(status C.WGPURequestDeviceStatus, device C.WGPUDevice, message C.WGPUStringView, userdata unsafe.Pointer) {
	handle := lookupHandle(userdata)
	defer handle.Delete()

	cb, ok := handle.Value().(requestDeviceCb)
	if ok {
		device := releaseOnGC(&Device{ref: device})
		cb(RequestDeviceStatus(status), device, C.GoStringN(message.data, C.int(message.length)))
	}
}

// newDeviceExtras is the wgpu-native part of a device descriptor, in C memory
// for freeDeviceExtras to free, or nil when the descriptor asks for none of it.
func newDeviceExtras(descriptor *DeviceDescriptor) *C.WGPUDeviceExtras {
	if descriptor.TracePath == "" && descriptor.MemoryHints == MemoryHintsUndefined {
		return nil
	}

	extras := callocOne[C.WGPUDeviceExtras]()
	extras.chain.sType = C.WGPUSType_DeviceExtras

	if descriptor.TracePath != "" {
		extras.tracePath.data = C.CString(descriptor.TracePath)
		extras.tracePath.length = C.WGPU_STRLEN
	}

	extras.memoryHints = C.WGPUMemoryHints(descriptor.MemoryHints)
	extras.suballocatedDeviceMemoryBlockSizeStart = C.uint64_t(descriptor.SuballocatedDeviceMemoryBlockSizeStart)
	extras.suballocatedDeviceMemoryBlockSizeEnd = C.uint64_t(descriptor.SuballocatedDeviceMemoryBlockSizeEnd)
	return extras
}

func freeDeviceExtras(extras *C.WGPUDeviceExtras) {
	if extras.tracePath.data != nil {
		free(extras.tracePath.data)
	}
	free(extras)
}

func (g *Adapter) RequestDevice(descriptor *DeviceDescriptor) (*Device, error) {
	var desc *C.WGPUDeviceDescriptor = nil

	if descriptor != nil {
		// In C memory: it carries the lost callback's handle, a pointer into Go
		// memory, which cgo refuses inside a Go-allocated argument.
		desc = callocOne[C.WGPUDeviceDescriptor]()
		defer free(desc)

		if descriptor.Label != "" {
			label := C.CString(descriptor.Label)
			defer free(label)

			desc.label.data = label
			desc.label.length = C.WGPU_STRLEN
		}

		requiredFeatureCount := len(descriptor.RequiredFeatures)
		if requiredFeatureCount != 0 {
			requiredFeatures, requiredFeaturesSlice := callocSlice[C.WGPUFeatureName](requiredFeatureCount)
			defer free(requiredFeatures)

			for idx, feature := range descriptor.RequiredFeatures {
				requiredFeaturesSlice[idx] = C.WGPUFeatureName(feature)
			}

			desc.requiredFeatures = requiredFeatures
			desc.requiredFeatureCount = C.size_t(requiredFeatureCount)
		}

		if descriptor.RequiredLimits != nil {
			l := descriptor.RequiredLimits

			requiredLimits := callocOne[C.WGPULimits]()
			defer free(requiredLimits)

			*requiredLimits = C.WGPULimits{
				maxTextureDimension1D:                     C.uint32_t(l.MaxTextureDimension1D),
				maxTextureDimension2D:                     C.uint32_t(l.MaxTextureDimension2D),
				maxTextureDimension3D:                     C.uint32_t(l.MaxTextureDimension3D),
				maxTextureArrayLayers:                     C.uint32_t(l.MaxTextureArrayLayers),
				maxBindGroups:                             C.uint32_t(l.MaxBindGroups),
				maxBindingsPerBindGroup:                   C.uint32_t(l.MaxBindingsPerBindGroup),
				maxDynamicUniformBuffersPerPipelineLayout: C.uint32_t(l.MaxDynamicUniformBuffersPerPipelineLayout),
				maxDynamicStorageBuffersPerPipelineLayout: C.uint32_t(l.MaxDynamicStorageBuffersPerPipelineLayout),
				maxSampledTexturesPerShaderStage:          C.uint32_t(l.MaxSampledTexturesPerShaderStage),
				maxSamplersPerShaderStage:                 C.uint32_t(l.MaxSamplersPerShaderStage),
				maxStorageBuffersPerShaderStage:           C.uint32_t(l.MaxStorageBuffersPerShaderStage),
				maxStorageTexturesPerShaderStage:          C.uint32_t(l.MaxStorageTexturesPerShaderStage),
				maxUniformBuffersPerShaderStage:           C.uint32_t(l.MaxUniformBuffersPerShaderStage),
				maxUniformBufferBindingSize:               C.uint64_t(l.MaxUniformBufferBindingSize),
				maxStorageBufferBindingSize:               C.uint64_t(l.MaxStorageBufferBindingSize),
				minUniformBufferOffsetAlignment:           C.uint32_t(l.MinUniformBufferOffsetAlignment),
				minStorageBufferOffsetAlignment:           C.uint32_t(l.MinStorageBufferOffsetAlignment),
				maxVertexBuffers:                          C.uint32_t(l.MaxVertexBuffers),
				maxBufferSize:                             C.uint64_t(l.MaxBufferSize),
				maxVertexAttributes:                       C.uint32_t(l.MaxVertexAttributes),
				maxVertexBufferArrayStride:                C.uint32_t(l.MaxVertexBufferArrayStride),
				maxInterStageShaderVariables:              C.uint32_t(l.MaxInterStageShaderVariables),
				maxColorAttachments:                       C.uint32_t(l.MaxColorAttachments),
				maxComputeWorkgroupStorageSize:            C.uint32_t(l.MaxComputeWorkgroupStorageSize),
				maxComputeInvocationsPerWorkgroup:         C.uint32_t(l.MaxComputeInvocationsPerWorkgroup),
				maxComputeWorkgroupSizeX:                  C.uint32_t(l.MaxComputeWorkgroupSizeX),
				maxComputeWorkgroupSizeY:                  C.uint32_t(l.MaxComputeWorkgroupSizeY),
				maxComputeWorkgroupSizeZ:                  C.uint32_t(l.MaxComputeWorkgroupSizeZ),
				maxComputeWorkgroupsPerDimension:          C.uint32_t(l.MaxComputeWorkgroupsPerDimension),
				maxImmediateSize:                          C.uint32_t(l.MaxImmediateSize),
			}
			desc.requiredLimits = requiredLimits

			nativeLimits := callocOne[C.WGPUNativeLimits]()
			defer free(nativeLimits)

			nativeLimits.chain.next = nil
			nativeLimits.chain.sType = C.WGPUSType_NativeLimits
			nativeLimits.maxNonSamplerBindings = C.uint32_t(l.MaxNonSamplerBindings)

			desc.requiredLimits.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(nativeLimits))
		}

		if deviceExtras := newDeviceExtras(descriptor); deviceExtras != nil {
			defer freeDeviceExtras(deviceExtras)
			desc.nextInChain = (*C.WGPUChainedStruct)(unsafe.Pointer(deviceExtras))
		}
	}

	// Every device records its loss, for Device.Lost (see
	// gowebgpu_device_lost). Allocated in C, and never freed: the record must
	// outlive any report wgpu makes, and a device is rarely made.
	lost := callocOne[C.gowebgpu_device_lost]()
	if desc == nil {
		desc = callocOne[C.WGPUDeviceDescriptor]()
		defer free(desc)
	}
	desc.deviceLostCallbackInfo = C.WGPUDeviceLostCallbackInfo{
		callback:  C.WGPUDeviceLostCallback(C.gowebgpu_device_lost_record_c),
		userdata1: unsafe.Pointer(lost),
	}

	var status RequestDeviceStatus
	var device *Device

	var cb requestDeviceCb = func(s RequestDeviceStatus, d *Device, _ string) {
		status = s
		device = d
	}
	handle := newHandle(cb)
	C.wgpuAdapterRequestDevice(g.ref, desc, C.WGPURequestDeviceCallbackInfo{
		callback:  C.WGPURequestDeviceCallback(C.gowebgpu_request_device_callback_c),
		userdata1: handle.ToPointer(),
	})

	if status != RequestDeviceStatusSuccess {
		return nil, errors.New("failed to request device")
	}

	var onLost DeviceLostCallback
	if descriptor != nil {
		onLost = descriptor.DeviceLostCallback
	}
	deviceLosses.Store(device.ref, &deviceLoss{record: lost, onLost: onLost})
	return device, nil
}

// deviceLoss is a device's loss record and the callback to tell of it.
type deviceLoss struct {
	record *C.gowebgpu_device_lost
	onLost DeviceLostCallback
	told   sync.Once
}

// deviceLosses maps each device RequestDevice made to its deviceLoss.
var deviceLosses sync.Map // C.WGPUDevice → *deviceLoss

// Lost reports whether the device has been lost, why, and wgpu's message. A
// lost device must not be used: on a lost device wgpu-native aborts the
// process in some calls instead of returning an error, such as
// wgpuSurfaceGetCurrentTexture ("Parent device is lost"). Check Lost before
// such a call.
//
// wgpu reports a loss from inside a later call on the device, so Lost is
// true only after that call. The descriptor's DeviceLostCallback, if any, is
// called once, by the first Lost that sees the loss, on its goroutine.
func (g *Device) Lost() (reason DeviceLostReason, message string, lost bool) {
	if g == nil || g.ref == nil {
		return 0, "", false
	}
	v, ok := deviceLosses.Load(g.ref)
	if !ok {
		return 0, "", false
	}
	l := v.(*deviceLoss)
	if C.gowebgpu_device_lost_get(l.record) == 0 {
		return 0, "", false
	}
	reason = DeviceLostReason(l.record.reason)
	message = C.GoString(&l.record.message[0])
	if l.onLost != nil {
		l.told.Do(func() { l.onLost(reason, message) })
	}
	return reason, message, true
}
