// Package report provides a public API for KUTTL test report functionality.
package report

import "github.com/kudobuilder/kuttl/internal/report"

// This type alias is here to avoid breaking the only apparent active user of kuttl Go API,
// https://github.com/kube-green/kube-green/blob/main/tests/integration/kuttl_test.go

// TestSuites provides a type alias for report.TestSuites to maintain backward compatibility.
type Testsuites = report.Testsuites
type Testsuite = report.Testsuite
type Property = report.Property
type Properties = report.Properties
type Failure = report.Failure
type Testcase = report.Testcase
