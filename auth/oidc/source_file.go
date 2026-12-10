// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package oidcauth

import (
	"errors"
	"fmt"
	"os"

	oidctoken "github.com/DataDog/datadog-api-client-go/v2/auth/oidc/token"
)

// WithTokenFile reads the workload token from path on every exchange, so rotated files are picked up.
func WithTokenFile(path string) Option {
	return func(provider *Provider) error {
		if path == "" {
			return errors.New("workload token file path must not be empty")
		}
		provider.tokenFile = path
		return nil
	}
}

// WithTokenEnv reads the workload token from the named environment variable on every exchange.
func WithTokenEnv(name string) Option {
	return func(provider *Provider) error {
		if name == "" {
			return errors.New("workload token environment variable name must not be empty")
		}
		provider.tokenEnv = name
		return nil
	}
}

// rawToken reads the workload token, untrimmed, from the configured file or environment variable.
func (provider *Provider) rawToken() (string, error) {
	if provider.tokenFile != "" {
		content, err := oidctoken.ReadFile(provider.tokenFile)
		if err != nil {
			return "", err
		}
		return string(content), nil
	}
	value, ok := os.LookupEnv(provider.tokenEnv)
	if !ok {
		return "", fmt.Errorf("workload token environment variable %s is not set", provider.tokenEnv)
	}
	return value, nil
}
