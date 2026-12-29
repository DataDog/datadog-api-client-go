// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

//go:build unix

package oidctoken

import (
	"os"
	"syscall"
)

// O_NONBLOCK keeps a FIFO swapped in for the token file from blocking the open until a writer appears; regular files ignore it.
const tokenFileOpenFlags = os.O_RDONLY | syscall.O_NONBLOCK
