// Copyright 2026 Trustap. All rights reserved.
// Use of this source code is governed by an MIT
// licence that can be found in the LICENCE file.

package tests

import (
	"github.com/trustap/journey_tester/pkg/journey_tester"
)

func HealthCheck() *journey_tester.Journey {
	j := journey_tester.New("Health check")

	j.AddStep("Server responds to heartbeat", CheckHealth())

	return j
}

func CheckHealth() journey_tester.StepFunc {
	return func(c *journey_tester.Context) journey_tester.Step {
		return journey_tester.StrictStepConfig{
			Req: journey_tester.Req{
				URL:    c.Conf.Get("api.host") + "/heartbeat",
				Method: "GET",
			},
			Resp: journey_tester.StrictResp{
				Status: 204,
			},
		}
	}
}
