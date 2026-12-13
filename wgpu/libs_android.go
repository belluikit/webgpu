//go:build android

package wgpu

// The prebuilt wgpu-native library comes from one module per platform. Each is
// imported on its own platform only: Go's build record (go version -m) lists
// every module a binary compiles a package from, and tools gather the open
// source notices from that record (#39).
import _ "github.com/belluikit/webgpu/libs-android"
