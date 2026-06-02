// Copyright 2026 Trustap. All rights reserved.
// Use of this source code is governed by an MIT
// licence that can be found in the LICENCE file.

package journey_tester

import (
	"net/http"
)

// Deprecated: `StrictStepConfig` should be used instead, which performs strict
// response checking by default. `StrictStepConfig.AllowExtraProperties` can be
// used for temporary backwards-compatibility while migrating to
// `StrictStepConfig`, and can be used for requests to external resources, which
// don't require strict checking.
type StepConfig struct {
	Req      Req
	Resp     Resp
	Extracts Extracts
}

type Req struct {
	URL       string
	Method    string
	Headers   *map[string]string
	Body      any
	URLQuery  *map[string]string
	Form      *map[string]string
	BasicAuth *BasicAuth
	File      *File
}

type File struct {
	FieldName string
	FileName  string
}

type BasicAuth struct {
	Username string
	Password string
}

type Resp struct {
	Status int
	// `Schema` is a struct that contains the response data.
	Schema any
	// `Body` is the expected data, by field and value.
	Body      any
	RespFuncs []RespFunc
}

type RespFunc struct {
	Func func(body []byte) error
}

type Extracts struct {
	ObjectPaths map[string][]string
	Extractors  map[string]Extractor
}

type Extractor func(body []byte) (string, error)

func (config StepConfig) NewRequest(c *Context) (*http.Request, error) {
	return newRequest(config.Req)
}

func (config StepConfig) ParseResponse(res *http.Response) (*ParsedResponse, error) {
	return parseResponse(config.Resp, res, true)
}

func (config StepConfig) Extract(c *Context, parsedResp *ParsedResponse) error {
	return extract(config.Extracts, c, parsedResp)
}

type StrictStepConfig struct {
	Req      Req
	Resp     StrictResp
	Extracts Extracts
}

type StrictResp struct {
	Status int
	// `Schema` is a struct that contains the response data.
	Schema any
	// `Body` is the expected data, by field and value.
	Body      any
	RespFuncs []RespFunc
	// Setting `AllowExtraProperties` to `false` effectively turns off
	// strict response checking. It should only be used when checking
	// responses from external services like Stripe, since the payload
	// itself doesn't need to be tested, only certain fields.
	AllowExtraProperties bool
}

func (config StrictStepConfig) NewRequest(c *Context) (*http.Request, error) {
	return newRequest(config.Req)
}

func (config StrictStepConfig) ParseResponse(res *http.Response) (*ParsedResponse, error) {
	respConfig := config.Resp

	resp := Resp{
		Status:    respConfig.Status,
		Schema:    respConfig.Schema,
		Body:      respConfig.Body,
		RespFuncs: respConfig.RespFuncs,
	}

	return parseResponse(resp, res, respConfig.AllowExtraProperties)
}

func (config StrictStepConfig) Extract(c *Context, parsedResp *ParsedResponse) error {
	return extract(config.Extracts, c, parsedResp)
}
