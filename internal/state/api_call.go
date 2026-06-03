// Copyright 2026 Trustap. All rights reserved.
// Use of this source code is governed by an MIT
// licence that can be found in the LICENCE file.

package state

import (
	"4d63.com/optional"
)

type APICall struct {
	Request  optional.Optional[string]
	Response optional.Optional[string]
}
