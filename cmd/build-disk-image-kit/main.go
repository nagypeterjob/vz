package main

//go:generate go run . -source ../../internal/diskimagekit/bridge.swift -output ../../internal/diskimagekit/prebuilt

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	source := flag.String("source", "bridge.swift", "path to the Swift bridge source")
	output := flag.String("output", "prebuilt", "directory for generated bridge objects")
	flag.Parse()

	if err := run(*source, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(source, output string) error {
	sdkPath, err := xcrun("--sdk", "macosx", "--show-sdk-path")
	if err != nil {
		return err
	}
	sdkVersion, err := xcrun("--sdk", "macosx", "--show-sdk-version")
	if err != nil {
		return err
	}
	if !strings.HasPrefix(sdkVersion, "27.") {
		return fmt.Errorf("DiskImageKit bridge requires the macOS 27 SDK; selected SDK is %s", sdkVersion)
	}

	source, err = filepath.Abs(source)
	if err != nil {
		return fmt.Errorf("resolve Swift bridge source: %w", err)
	}
	output, err = filepath.Abs(output)
	if err != nil {
		return fmt.Errorf("resolve output directory: %w", err)
	}
	if err := os.MkdirAll(output, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	moduleCache, err := os.MkdirTemp("", "vz-diskimagekit-module-cache-")
	if err != nil {
		return fmt.Errorf("create Swift module cache: %w", err)
	}
	defer os.RemoveAll(moduleCache)

	// DiskImageKit itself is macOS 27 only, so the bridge deployment target matches
	// the -mmacosx-version-min the cgo package uses.
	targets := []struct {
		goarch string
		target string
	}{
		{goarch: "arm64", target: "arm64-apple-macosx27.0"},
		{goarch: "amd64", target: "x86_64-apple-macosx27.0"},
	}
	for _, target := range targets {
		object := filepath.Join(output, "bridge_"+target.goarch+".o")
		cmd := exec.Command("xcrun", "swiftc",
			"-parse-as-library",
			"-emit-object",
			"-O",
			"-module-cache-path", moduleCache,
			"-target", target.target,
			"-sdk", sdkPath,
			"-o", object,
			source,
		)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("compile DiskImageKit bridge for %s: %w", target.goarch, err)
		}
		fmt.Printf("generated %s\n", object)
	}
	return nil
}

func xcrun(args ...string) (string, error) {
	cmd := exec.Command("xcrun", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("xcrun %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(output)), nil
}
