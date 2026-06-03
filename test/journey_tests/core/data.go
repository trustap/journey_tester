// Copyright 2026 Trustap. All rights reserved.
// Use of this source code is governed by an MIT
// licence that can be found in the LICENCE file.

package tests

import (
	"github.com/trustap/journey_tester/pkg/journey"
)

var DataJourneys = &journey.DataJourneys{
	Create: []*journey.Journey{
		CreateTestUser(
			"buyer",
			"users.buyer.email",
			"users.buyer.password",
		),
	},
	Verify: []*journey.Journey{},
	Load:   []*journey.Journey{},
	Delete: []*journey.Journey{},
}

func CreateTestUser(
	userDescr string,
	emailVarName string,
	passwordVarName string,
) *journey.Journey {
	j := journey.New("Create " + userDescr)

	j.AddStep("Create new user", CreateUser(emailVarName, passwordVarName))

	return j
}

func CreateUser(emailVarName, passwordVarName string) journey.StepFunc {
	return func(c *journey.Context) journey.Step {
		return journey.StrictStepConfig{
			Req: journey.Req{
				URL:    c.Conf.Get("api.host") + "/v1/users",
				Method: "POST",
				Headers: &map[string]string{
					"Content-Type": journey.ContentTypeApplicationXWWWFormURLencoded,
				},
				Form: &map[string]string{
					// FIXME `c.Conf.Get()` has special
					// behaviour here; update it to be
					// clearer.
					"email":    c.Conf.Get(emailVarName),
					"password": c.Conf.Get(passwordVarName),
				},
			},
			Resp: journey.StrictResp{
				Status: 200,
				Schema: &struct{}{},
				Body: &map[string]any{
					"id": nil,
				},
			},
			Extracts: journey.Extracts{
				ObjectPaths: map[string][]string{
					"test_seller_id": {"id"},
				},
			},
		}
	}
}
