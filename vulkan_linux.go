package main

import (
	"bytes"
	"fmt"

	"github.com/ebitengine/purego"
)

// Only query the Vulkan loader. No display, validation layers, extra packages
// or logical device are needed to enumerate physical adapters.
func probeVulkan() (name, version string) {
	lib, err := purego.Dlopen("libvulkan.so.1", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return "", ""
	}
	defer purego.Dlclose(lib)
	// VkInstanceCreateInfo has no enabled layers, extensions or application info.
	type createInfo struct {
		Type           uint32
		Next           uintptr
		Flags          uint32
		App            uintptr
		LayerCount     uint32
		Layers         uintptr
		ExtensionCount uint32
		Extensions     uintptr
	}
	// Prefix of VkPhysicalDeviceProperties followed by aligned storage for
	// pipelineCacheUUID, limits and sparseProperties, whose values we ignore.
	type properties struct {
		APIVersion, Driver, Vendor, Device, Kind uint32
		Name                                     [256]byte
		Rest                                     [128]uint64
	}
	var create func(*createInfo, uintptr, *uintptr) int32
	var destroy func(uintptr, uintptr)
	var devices func(uintptr, *uint32, *uintptr) int32
	var props func(uintptr, *properties)
	for symbol, target := range map[string]any{
		"vkCreateInstance": &create, "vkDestroyInstance": &destroy,
		"vkEnumeratePhysicalDevices": &devices, "vkGetPhysicalDeviceProperties": &props,
	} {
		fn, err := purego.Dlsym(lib, symbol)
		if err != nil {
			return "", ""
		}
		purego.RegisterFunc(target, fn)
	}
	var instance uintptr
	if create(&createInfo{Type: 1}, 0, &instance) != 0 {
		return "", ""
	}
	defer destroy(instance, 0)
	var count uint32
	if devices(instance, &count, nil) != 0 || count == 0 || count > 256 {
		return "", ""
	}
	list := make([]uintptr, count)
	if devices(instance, &count, &list[0]) != 0 {
		return "", ""
	}
	var best uint32
	for _, d := range list[:count] {
		var p properties
		props(d, &p)
		// Integrated, discrete and virtual GPUs only. A software rasterizer
		// (VK_PHYSICAL_DEVICE_TYPE_CPU) must not turn a missing driver green.
		if p.Kind < 1 || p.Kind > 3 || p.APIVersion <= best {
			continue
		}
		best = p.APIVersion
		name = string(bytes.SplitN(p.Name[:], []byte{0}, 2)[0])
		version = fmt.Sprintf("%d.%d", best>>22&127, best>>12&1023)
	}
	return
}
