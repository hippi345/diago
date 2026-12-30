// SPDX-License-Identifier: MPL-2.0
// SPDX-FileCopyrightText: Copyright (c) 2024, Emir Aganovic

package diago

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRegisterUnregisterDeferCallsCancel guards against discarding the cancel
// func from context.WithTimeout in Register's unregister defer (issue #164).
func TestRegisterUnregisterDeferCallsCancel(t *testing.T) {
	src, err := os.ReadFile("diago.go")
	require.NoError(t, err)

	start := strings.Index(string(src), "// Unregister\n\tdefer func() {")
	require.NotEqual(t, -1, start, "unregister defer block not found")

	end := strings.Index(string(src[start:]), "\n\tfor i := 0; ; i++")
	require.NotEqual(t, -1, end, "Register qualify loop not found after unregister defer")

	block := string(src[start : start+end])
	require.NotContains(t, block, `ctx, _ := context.WithTimeout`, "cancel must not be discarded")
	require.Contains(t, block, "defer cancel()", "cancel from unregister timeout must be invoked")
}