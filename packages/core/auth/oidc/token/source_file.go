// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package oidctoken

import (
	"context"
	"errors"
	"fmt"
	"os"
)

// WithTokenFile reads the workload token from path on every exchange, so rotated files are picked up.
func WithTokenFile(path string) Option {
	return func(provider *Provider) error {
		if path == "" {
			return errors.New("workload token file path must not be empty")
		}
		return provider.setSource(func(context.Context, *Provider, string) (string, error) {
			content, err := ReadFile(path)
			return string(content), err
		})
	}
}

// WithTokenEnv reads the workload token from the named environment variable on every exchange.
func WithTokenEnv(name string) Option {
	return func(provider *Provider) error {
		if name == "" {
			return errors.New("workload token environment variable name must not be empty")
		}
		return provider.setSource(func(context.Context, *Provider, string) (string, error) {
			value, ok := os.LookupEnv(name)
			if !ok {
				return "", fmt.Errorf("workload token environment variable %s is not set", name)
			}
			return value, nil
		})
	}
}
