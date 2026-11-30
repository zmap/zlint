/*
 * ZLint Copyright 2026 Regents of the University of Michigan
 *
 * Licensed under the Apache License, Version 2.0 (the "License"); you may not
 * use this file except in compliance with the License. You may obtain a copy
 * of the License at http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
 * implied. See the License for the specific language governing
 * permissions and limitations under the License.
 */

package ctpolicy

import (
	"sync"

	"github.com/zmap/zcrypto/x509"
	"github.com/zmap/zlint/v3/lint"
	"github.com/zmap/zlint/v3/util"
)

// Config is the per-lint configuration. The log list is supplied by the user rather than
// embedded so that it is never stale and its licensing stays with the publisher.
type Config struct {
	LogListPath string `toml:"log_list_path"`
	// CapSCTsPerOperator enforces the per-operator maximum from Apple's published table. Apple's
	// trust code does not enforce it today, so it is off by default.
	CapSCTsPerOperator bool `toml:"cap_scts_per_operator"`
}

// Lint adapts a Policy to a zlint certificate lint. It is not applicable unless
// log_list_path is configured for the lint.
type Lint struct {
	Policy Policy
	Config Config
}

type cachedLogList struct {
	once sync.Once
	logs LogList
	err  error
}

// logListCache holds parsed log lists by path. zlint builds a new Lint for every certificate,
// so the cache has to outlive the instance or the file would be re-read and re-parsed each time.
// A list is loaded once per path for the life of the process, including a load failure.
var logListCache sync.Map

func loadCachedLogList(path string) (LogList, error) {
	entry, _ := logListCache.LoadOrStore(path, &cachedLogList{})
	cached := entry.(*cachedLogList)
	cached.once.Do(func() { cached.logs, cached.err = LoadLogList(path) })
	return cached.logs, cached.err
}

// Configure implements lint.Configurable.
func (l *Lint) Configure() interface{} {
	return &l.Config
}

// CheckApplies returns true for configured, non-precertificate subscriber certificates.
func (l *Lint) CheckApplies(c *x509.Certificate) bool {
	return l.Config.LogListPath != "" && util.IsSubscriberCert(c) && !util.IsExtInCert(c, util.CtPoisonOID)
}

// Execute evaluates the certificate's embedded SCTs.
func (l *Lint) Execute(c *x509.Certificate) *lint.LintResult {
	logs, err := loadCachedLogList(l.Config.LogListPath)
	if err != nil {
		return &lint.LintResult{Status: lint.Fatal, Details: "unable to load CT log list: " + err.Error()}
	}
	policy := l.Policy
	if l.Config.CapSCTsPerOperator {
		policy.CapSCTsPerOperator = true
	}
	result := policy.Evaluate(c, logs)
	if result.Satisfied {
		return &lint.LintResult{Status: lint.Pass}
	}
	// A Notice and not a Warn: SCTs delivered by OCSP stapling or a TLS extension are invisible to
	// a lint that sees only the certificate, so an unsatisfied result is not deterministic.
	return &lint.LintResult{Status: lint.Notice, Details: result.String()}
}
