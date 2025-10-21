// Copyright 2025.
// SPDX-License-Identifier: Apache-2.0

package http

import (
	"github.com/go-playground/validator/v10"
)

// httpSourceValidator is a package-level validator instance that is reused across all reconciliations.
// validator.Validator is thread-safe and designed for concurrent use, making this safe to share.
var httpSourceValidator = validator.New()
