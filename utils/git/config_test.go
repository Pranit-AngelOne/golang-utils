// Copyright (C) 2020-2027 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package git

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewConfig(t *testing.T) {
	require.NoError(t, DefaultLimits().Validate()) //nolint:typecheck
}
