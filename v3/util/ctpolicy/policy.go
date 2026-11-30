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
	"fmt"
	"time"

	"github.com/zmap/zcrypto/x509"
	"github.com/zmap/zcrypto/x509/ct"
)

const shortLifetimeDays = 180

// Policy describes how a CT-enforcing client evaluates embedded SCTs.
type Policy struct {
	// RequireTwoOperators requires the counted SCTs to come from at least two distinct log
	// operators, as Chrome, Android and Firefox do.
	RequireTwoOperators bool
	// CapSCTsPerOperator limits how many SCTs from one operator count (1 for lifetimes of
	// 180 days or less, 2 for longer). Apple publishes this limit but its trust code does not
	// enforce it, so it is opt-in.
	CapSCTsPerOperator bool
	// RetiredRelativeToEarliestSCT evaluates a retired log against the earliest SCT in the
	// certificate rather than the log's own SCT, as Chrome and Android do.
	RetiredRelativeToEarliestSCT bool
	// CheckShardWindow ignores SCTs from temporally sharded logs whose window does not contain
	// the certificate's notAfter.
	CheckShardWindow bool
	// CheckReadOnly ignores SCTs a read-only log issued after it was frozen.
	CheckReadOnly bool
	// ExactLifetime measures the lifetime as notAfter minus notBefore. When false, validity is
	// inclusive and any partial day counts as a full day, per RFC 5280.
	ExactLifetime bool
	// FourSCTsAboveDays, when positive, requires four SCTs for lifetimes above that many days.
	FourSCTsAboveDays int
}

var (
	// Apple follows the logic of Apple's trust evaluation (trustd, CertificateTransparency.m)
	// and the lifetime table on https://support.apple.com/en-us/103214, without the
	// per-operator maximum.
	Apple = Policy{CheckShardWindow: true, CheckReadOnly: true, ExactLifetime: true, FourSCTsAboveDays: 825}
	// Chrome follows https://googlechrome.github.io/CertificateTransparency/ct_policy.html.
	// Android uses the same rules with its own log list.
	Chrome = Policy{RequireTwoOperators: true, RetiredRelativeToEarliestSCT: true}
	// Firefox follows https://wiki.mozilla.org/SecurityEngineering/Certificate_Transparency.
	Firefox = Policy{RequireTwoOperators: true}
)

// Result is the outcome of evaluating a certificate's embedded SCTs.
type Result struct {
	Satisfied     bool
	Required      int
	Counted       int
	Operators     int
	HasQualified  bool
	TotalEmbedded int
}

func (r Result) String() string {
	return fmt.Sprintf("%d of %d embedded SCTs count toward the policy (need %d; %d distinct operators; at least one currently qualified: %t)",
		r.Counted, r.TotalEmbedded, r.Required, r.Operators, r.HasQualified)
}

// LifetimeDays follows RFC 5280 inclusive validity, counting any partial day as a full day.
func LifetimeDays(notBefore, notAfter time.Time) int {
	seconds := int64(notAfter.Sub(notBefore)/time.Second) + 1
	return int((seconds + 86399) / 86400)
}

func sctTime(sct *ct.SignedCertificateTimestamp) time.Time {
	return time.UnixMilli(int64(sct.Timestamp))
}

func (p Policy) lifetimeExceeds(c *x509.Certificate, days int) bool {
	if p.ExactLifetime {
		return c.NotAfter.Sub(c.NotBefore) > time.Duration(days)*24*time.Hour
	}
	return LifetimeDays(c.NotBefore, c.NotAfter) > days
}

// Evaluate checks the embedded SCTs of c against the policy using the given log list.
func (p Policy) Evaluate(c *x509.Certificate, logs LogList) Result {
	required, perOperatorCap := 2, 1
	if p.lifetimeExceeds(c, shortLifetimeDays) {
		required, perOperatorCap = 3, 2
	}
	if p.FourSCTsAboveDays > 0 && p.lifetimeExceeds(c, p.FourSCTsAboveDays) {
		required, perOperatorCap = 4, 4
	}

	earliest := time.Time{}
	for i, sct := range c.SignedCertificateTimestampList {
		if t := sctTime(sct); i == 0 || t.Before(earliest) {
			earliest = t
		}
	}

	seen := make(map[ct.SHA256Hash]bool)
	perOperator := make(map[string]int)
	hasQualified := false
	for _, sct := range c.SignedCertificateTimestampList {
		info, known := logs[sct.LogID]
		if !known || seen[sct.LogID] {
			continue
		}
		t := sctTime(sct)
		if p.CheckShardWindow && !info.InShardWindow(c.NotAfter) {
			continue
		}
		if p.CheckReadOnly && info.FrozenBefore(t) {
			continue
		}
		evalTime := t
		if p.RetiredRelativeToEarliestSCT {
			evalTime = earliest
		}
		if !info.CountsAt(evalTime) {
			continue
		}
		seen[sct.LogID] = true
		// The operator at the time of the SCT is what each client's policy uses, so a log that
		// changed hands keeps counting under its original operator for older SCTs.
		perOperator[info.OperatorAt(t)]++
		hasQualified = hasQualified || info.CurrentlyQualified()
	}

	counted := 0
	for _, n := range perOperator {
		if p.CapSCTsPerOperator && n > perOperatorCap {
			n = perOperatorCap
		}
		counted += n
	}

	satisfied := hasQualified && counted >= required
	if p.RequireTwoOperators {
		satisfied = satisfied && len(perOperator) >= 2
	}
	return Result{
		Satisfied:     satisfied,
		Required:      required,
		Counted:       counted,
		Operators:     len(perOperator),
		HasQualified:  hasQualified,
		TotalEmbedded: len(c.SignedCertificateTimestampList),
	}
}
