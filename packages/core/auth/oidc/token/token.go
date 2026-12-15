// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

// Package oidctoken acquires, reads and scope-checks custom OIDC workload tokens; it imports only the standard library so callers need not link the API client.
package oidctoken

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const maxTokenSize = 64 * 1024

// ReadFile returns a token file's raw contents; it refuses non-regular files before and after opening, because opening a FIFO blocks.
func ReadFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("opening workload token file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("workload token file is not a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening workload token file: %w", err)
	}
	defer file.Close()
	if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("workload token file is not a regular file")
	}
	content, err := io.ReadAll(io.LimitReader(file, maxTokenSize+1))
	if err != nil {
		return nil, fmt.Errorf("reading workload token file: %w", err)
	}
	return content, nil
}

// Normalize trims a raw workload token and refuses one that is empty, oversized, or contains whitespace or non-printable characters.
func Normalize(raw string) (string, error) {
	token := strings.TrimSpace(raw)
	if token == "" {
		return "", errors.New("workload token is empty")
	}
	if len(token) > maxTokenSize {
		return "", fmt.Errorf("workload token exceeds %d bytes", maxTokenSize)
	}
	for i := 0; i < len(token); i++ {
		if token[i] < 0x21 || token[i] > 0x7e {
			return "", errors.New("workload token contains whitespace or non-printable characters")
		}
	}
	return token, nil
}
