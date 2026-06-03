// Copyright 2026 Trustap. All rights reserved.
// Use of this source code is governed by an MIT
// licence that can be found in the LICENCE file.

package state

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/trustap/journey_tester/internal/report"
)

type Config struct {
	values             map[string]string
	printer            report.Printer
	testEmailNamespace string
}

func NewConfig(values map[string]string, printer report.Printer, testEmailNamespace string) *Config {
	return &Config{
		values:             values,
		printer:            printer,
		testEmailNamespace: testEmailNamespace,
	}
}

func (c *Config) Get(key string) string {
	if val, ok := c.values[key]; ok {
		return val
	}
	// Try to create value only if `key` not found in `local config`.
	if val, ok := c.createEmailAndPasswordConfigValues(key); ok {
		return val
	}

	c.printer.PrintError(fmt.Sprint("missing extracted value ", key))
	panic(fmt.Sprintf("missing extracted value for key: %v", key))
}

func (c *Config) GetInt(key string) int {
	str := c.Get(key)
	i, err := strconv.ParseFloat(str, 64)
	if err != nil {
		c.printer.PrintError(fmt.Sprint("missing extracted value ", key))
		panic(fmt.Sprintf("failed to get int value key: %v value: %v", key, str))
	}
	return int(i)
}

func (c *Config) GetDuration(key string) time.Duration {
	val := c.Get(key)
	d, err := time.ParseDuration(val)
	if err != nil {
		c.printer.PrintError(fmt.Sprintf("error parsing duration key: %s value: %s", key, val))
		panic(fmt.Sprintf("failed to get duration value key: %s value: %s", key, val))
	}
	return d
}

// `createEmailAndPasswordConfigValues` returns a new email or password corresponding to
// a `key` value of `user.<key>.email` and `user.<key>.password`.
func (c *Config) createEmailAndPasswordConfigValues(key string) (string, bool) {
	split := strings.Split(key, ".")
	ln := len(split)

	if ln == 3 && split[0] == "users" && split[2] == "email" {
		return split[1] + "." + c.testEmailNamespace, true
	}
	if ln == 3 && split[0] == "users" && split[2] == "password" {
		return "password", true
	}

	return "", false
}
