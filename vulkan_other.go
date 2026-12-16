//go:build !linux

package main

func probeVulkan() (string, string) { return "", "" }
