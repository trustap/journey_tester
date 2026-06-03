// Copyright 2026 Trustap. All rights reserved.
// Use of this source code is governed by an MIT
// licence that can be found in the LICENCE file.

package tests

import (
	"github.com/trustap/journey_tester/pkg/journey"
)

func HealthCheck() *journey.Journey {
	j := journey.New("Health check")

	j.AddStep("Server responds to heartbeat", CheckHealth())

	return j
}

func CheckHealth() journey.StepFunc {
	return func(c *journey.Context) journey.Step {
		return journey.StrictStepConfig{
			Req: journey.Req{
				URL:    c.Conf.Get("api.host") + "/heartbeat",
				Method: "GET",
			},
			Resp: journey.StrictResp{
				Status: 204,
			},
		}
	}
}
