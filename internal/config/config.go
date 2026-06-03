// Copyright 2026 Trustap. All rights reserved.
// Use of this source code is governed by an MIT
// licence that can be found in the LICENCE file.

package config

import (
	"flag"
	"fmt"
	"regexp"
	"strings"

	"4d63.com/optional"
	"github.com/trustap/journey_tester/internal/load_report"
	"github.com/trustap/journey_tester/internal/report"
	"github.com/trustap/journey_tester/pkg/hashset"
)

type JourneyTesterConfig struct {
	CreateData       bool
	DeleteData       bool
	PreDeleteData    bool
	SkipTesting      bool
	SkipVerify       bool
	LoadTesting      bool
	Groups           hashset.Set[string]
	SkipGroups       hashset.Set[string]
	ManualGroups     hashset.Set[string]
	Run              *regexp.Regexp
	NumThreads       optional.Optional[int]
	Printer          report.Printer
	LoadPrinter      load_report.Printer
	Timeout          optional.Optional[int]
	ConfigFile       string
	SampleConfigFile string
	ResultDir        string
}

func ParseFlags() (*JourneyTesterConfig, error) {
	createData := flag.Bool("create", false, "if true, creates test data")
	deleteData := flag.Bool("delete", false, "if true, deletes test data after running tests")
	preDeleteData := flag.Bool("pre-delete", false, "if true, deletes test data before running tests; failures don't prevent tests")
	skipTesting := flag.Bool("skip-testing", false, "if true, skips running the tests")
	loadTesting := flag.Bool("load-testing", false, "if true, runs journey as a load test")
	numThreads := flag.Int("num-threads", 0, "the number of threads to run in parallel")
	timeout := flag.Int("timeout", 0, "the time in second to cancel the load test execution")
	groups := flag.String("groups", "", "list of comma separated groups to run")
	skipGroups := flag.String("skip-groups", "", "list of comma separated groups to not run")
	manualGroups := flag.String("manual-groups", "", "allow manual tests to run if they contain any of these groups")
	run := flag.String("run", "", "only run tests whose path matches this regular expression")
	skipVerify := flag.Bool("skip-verify", false, "skip verifying the data required")
	output := flag.String("output", "full", "can be set to `minimal` for minimal output")
	configFile := flag.String("config", "configs/journey_tester.yaml", "the journey tester config")
	sampleConfigFile := flag.String("sample-config", "configs/journey_tester.sample.yaml", "the journey tester config")
	resultDir := flag.String("result-dir", "target/journey_tester", "the directory where results will be put; it must already exist")

	flag.Parse()

	fc := &JourneyTesterConfig{}
	if createData != nil {
		fc.CreateData = *createData
	}
	if deleteData != nil {
		fc.DeleteData = *deleteData
	}
	if preDeleteData != nil {
		fc.PreDeleteData = *preDeleteData
	}
	if skipTesting != nil {
		fc.SkipTesting = *skipTesting
	}
	if skipVerify != nil {
		fc.SkipVerify = *skipVerify
	}
	if loadTesting != nil {
		fc.LoadTesting = *loadTesting
	}
	if numThreads != nil {
		fc.NumThreads = optional.Empty[int]()
		if *numThreads > 0 {
			fc.NumThreads = optional.OfPtr[int](numThreads)
		}
	}
	if timeout != nil {
		fc.Timeout = optional.Empty[int]()
		if *timeout > 0 {
			fc.Timeout = optional.OfPtr[int](timeout)
		}
	}
	if groups != nil && len(*groups) > 0 {
		fc.Groups = hashset.SetFromSlice(strings.Split(*groups, ","))
	}
	if manualGroups != nil && len(*manualGroups) > 0 {
		fc.ManualGroups = hashset.SetFromSlice(strings.Split(*manualGroups, ","))
	}
	if skipGroups != nil && len(*skipGroups) > 0 {
		fc.SkipGroups = hashset.SetFromSlice(strings.Split(*skipGroups, ","))
	}
	if configFile != nil {
		fc.ConfigFile = *configFile
	}
	if sampleConfigFile != nil {
		fc.SampleConfigFile = *sampleConfigFile
	}
	if resultDir != nil {
		fc.ResultDir = *resultDir
	}
	fc.Printer = report.NewLogPrinter()
	fc.LoadPrinter = load_report.NewMinimalPrinter()
	if *output == "minimal" {
		fc.Printer = report.NewMinimalPrinter()
	}

	if run != nil {
		re, err := regexp.Compile(*run)
		if err != nil {
			return nil, fmt.Errorf("couldn't compile regex for `-run`: %w", err)
		}
		fc.Run = re
	}
	return fc, nil
}
