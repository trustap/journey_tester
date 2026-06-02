// Copyright 2026 Trustap. All rights reserved.
// Use of this source code is governed by an MIT
// licence that can be found in the LICENCE file.

package journey_tester

import (
	"time"

	"4d63.com/optional"
)

func NewStep(desc string, conf StepFunc) *StepDefn {
	return &StepDefn{
		Type: StepTypeRequest,
		Desc: desc,
		Conf: conf,
	}
}

type StepDefn struct {
	Type            StepType
	Desc            string
	Conf            StepFunc
	IsCleanUpStep   bool
	PollTimeoutConf optional.Optional[string]
	WaitTime        *time.Duration
}

type StepType string

const (
	StepTypeWait    StepType = "wait_step"
	StepTypeRequest StepType = "request_step"
)

type StepFunc func(c *Context) Step
