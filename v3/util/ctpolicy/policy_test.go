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
	"testing"
	"time"

	"github.com/zmap/zcrypto/x509"
	"github.com/zmap/zcrypto/x509/ct"
)

var (
	issued  = time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	retired = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
)

func id(b byte) ct.SHA256Hash {
	var h ct.SHA256Hash
	h[0] = b
	return h
}

func testLogs() LogList {
	return LogList{
		id(1):  {Operator: "A", State: "usable"},
		id(2):  {Operator: "A", State: "usable"},
		id(3):  {Operator: "A", State: "usable"},
		id(4):  {Operator: "B", State: "usable"},
		id(5):  {Operator: "B", State: "rejected"},
		id(6):  {Operator: "B", State: "pending"},
		id(7):  {Operator: "B", State: "retired", StateTime: retired},
		id(8):  {Operator: "B", State: "usable", previousOperators: []previousOperator{{name: "A", endTime: issued.Add(time.Hour)}}},
		id(9):  {Operator: "C", State: "retired", StateTime: retired},
		id(10): {Operator: "B", State: "usable", ShardStart: issued.Add(24 * time.Hour * 400), ShardEnd: issued.Add(24 * time.Hour * 800)},
		id(11): {Operator: "B", State: "readonly", StateTime: issued.Add(-time.Hour)},
		id(12): {Operator: "B", State: "readonly", StateTime: issued.Add(time.Hour)},
	}
}

type sctSpec struct {
	log ct.SHA256Hash
	at  time.Time
}

// cert builds a certificate with an RFC 5280 inclusive validity of the given number of days.
func cert(days int, scts ...sctSpec) *x509.Certificate {
	c := &x509.Certificate{NotBefore: issued, NotAfter: issued.Add(time.Duration(days)*24*time.Hour - time.Second)}
	for _, s := range scts {
		c.SignedCertificateTimestampList = append(c.SignedCertificateTimestampList,
			&ct.SignedCertificateTimestamp{LogID: s.log, Timestamp: uint64(s.at.UnixMilli())})
	}
	return c
}

func now(logs ...ct.SHA256Hash) []sctSpec {
	var out []sctSpec
	for _, l := range logs {
		out = append(out, sctSpec{log: l, at: issued})
	}
	return out
}

func withCap(p Policy) Policy {
	p.CapSCTsPerOperator = true
	return p
}

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name   string
		policy Policy
		days   int
		scts   []sctSpec
		want   bool
	}{
		{"apple short, two logs one operator counts both", Apple, 90, now(id(1), id(2)), true},
		{"apple with cap, two logs one operator", withCap(Apple), 90, now(id(1), id(2)), false},
		{"apple with cap, two operators", withCap(Apple), 90, now(id(1), id(4)), true},
		{"chrome short, one operator", Chrome, 90, now(id(1), id(2)), false},
		{"firefox short, one operator", Firefox, 90, now(id(1), id(2)), false},
		{"chrome short, two operators", Chrome, 90, now(id(1), id(4)), true},
		{"one log only", Apple, 90, now(id(1)), false},
		{"duplicate SCTs from one log", Apple, 90, now(id(1), id(1)), false},
		{"long cert needs three", Apple, 300, now(id(1), id(4)), false},
		{"apple long, three logs one operator", Apple, 300, now(id(1), id(2), id(3)), true},
		{"apple long with cap, three from one operator", withCap(Apple), 300, now(id(1), id(2), id(3)), false},
		{"chrome long, three logs one operator", Chrome, 300, now(id(1), id(2), id(3)), false},
		{"chrome long, three logs two operators", Chrome, 300, now(id(1), id(2), id(4)), true},
		{"apple very long needs four", Apple, 900, now(id(1), id(2), id(3)), false},
		{"apple very long with four", Apple, 900, now(id(1), id(2), id(3), id(4)), true},
		{"chrome above 825 still needs three", Chrome, 900, now(id(1), id(2), id(4)), true},
		{"rejected log ignored", Apple, 90, now(id(1), id(5)), false},
		{"pending log ignored", Chrome, 90, now(id(1), id(6)), false},
		{"unknown log ignored", Apple, 90, now(id(1), id(99)), false},
		{"retired log, SCT after retirement ignored", Apple, 90, []sctSpec{{id(1), issued}, {id(7), retired.Add(time.Minute)}}, false},
		{"retired log, SCT before retirement counts", Apple, 90, []sctSpec{{id(1), issued}, {id(7), retired.Add(-time.Minute)}}, true},
		{"previous operator resolved at SCT time", Chrome, 90, now(id(1), id(8)), false},
		{"only retired logs: no currently qualified SCT", Apple, 90, []sctSpec{{id(7), issued}, {id(9), issued}}, false},
		{"chrome judges retired logs against earliest SCT", Chrome, 90, []sctSpec{{id(1), issued}, {id(7), retired.Add(time.Hour)}}, true},
		{"apple judges retired logs against their own SCT", Apple, 90, []sctSpec{{id(1), issued}, {id(7), retired.Add(time.Hour)}}, false},
		{"apple ignores logs whose shard excludes notAfter", Apple, 90, now(id(1), id(10)), false},
		{"chrome does not check shard windows", Chrome, 90, now(id(1), id(10), id(4)), true},
		{"apple ignores SCT issued after log was frozen", Apple, 90, now(id(1), id(11)), false},
		{"apple counts SCT issued before log was frozen", Apple, 90, now(id(1), id(12)), true},
		{"no SCTs", Chrome, 90, nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.policy.Evaluate(cert(tc.days, tc.scts...), testLogs())
			if got.Satisfied != tc.want {
				t.Errorf("satisfied=%v want %v (%s)", got.Satisfied, tc.want, got)
			}
		})
	}
}

func TestLifetimeBoundaries(t *testing.T) {
	two := now(id(1), id(4))
	exact := &x509.Certificate{NotBefore: issued, NotAfter: issued.Add(180 * 24 * time.Hour)}
	overByOneSecond := &x509.Certificate{NotBefore: issued, NotAfter: issued.Add(180*24*time.Hour + time.Second)}
	for _, c := range []*x509.Certificate{exact, overByOneSecond} {
		for _, s := range two {
			c.SignedCertificateTimestampList = append(c.SignedCertificateTimestampList,
				&ct.SignedCertificateTimestamp{LogID: s.log, Timestamp: uint64(s.at.UnixMilli())})
		}
	}
	tests := []struct {
		name   string
		policy Policy
		cert   *x509.Certificate
		want   bool
	}{
		{"apple: notAfter minus notBefore of exactly 180 days is short", Apple, exact, true},
		{"apple: one second over 180 days is long", Apple, overByOneSecond, false},
		{"chrome: inclusive validity rounds 180 days plus one second up to 181", Chrome, exact, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.policy.Evaluate(tc.cert, testLogs()); got.Satisfied != tc.want {
				t.Errorf("satisfied=%v want %v (%s)", got.Satisfied, tc.want, got)
			}
		})
	}
}

func TestAppleFourSCTBoundary(t *testing.T) {
	three := now(id(1), id(2), id(3))
	at825 := &x509.Certificate{NotBefore: issued, NotAfter: issued.Add(825 * 24 * time.Hour)}
	over825 := &x509.Certificate{NotBefore: issued, NotAfter: issued.Add(825*24*time.Hour + time.Second)}
	for _, c := range []*x509.Certificate{at825, over825} {
		for _, s := range three {
			c.SignedCertificateTimestampList = append(c.SignedCertificateTimestampList,
				&ct.SignedCertificateTimestamp{LogID: s.log, Timestamp: uint64(s.at.UnixMilli())})
		}
	}
	if got := Apple.Evaluate(at825, testLogs()); !got.Satisfied {
		t.Errorf("exactly 825 days needs three SCTs, got %s", got)
	}
	if got := Apple.Evaluate(over825, testLogs()); got.Satisfied {
		t.Errorf("825 days plus one second needs four SCTs, got %s", got)
	}
}

func TestLifetimeDays(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		end  time.Time
		want int
	}{
		{"exactly 180 days inclusive", start.Add(180*24*time.Hour - time.Second), 180},
		{"one second over rounds up", start.Add(180 * 24 * time.Hour), 181},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := LifetimeDays(start, tc.end); got != tc.want {
				t.Errorf("got %d want %d", got, tc.want)
			}
		})
	}
}

func TestShardWindowBounds(t *testing.T) {
	l := LogInfo{ShardStart: issued, ShardEnd: issued.Add(48 * time.Hour)}
	tests := []struct {
		name string
		at   time.Time
		want bool
	}{
		{"before start", issued.Add(-time.Second), false},
		{"at start is inclusive", issued, true},
		{"inside", issued.Add(24 * time.Hour), true},
		{"at end is exclusive", issued.Add(48 * time.Hour), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := l.InShardWindow(tc.at); got != tc.want {
				t.Errorf("got %v want %v", got, tc.want)
			}
		})
	}
	if !(LogInfo{}).InShardWindow(issued) {
		t.Error("a log without a shard window accepts every notAfter")
	}
}

const sampleList = `{"operators":[{"name":"Op","logs":[{"description":"a","log_id":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","state":{"readonly":{"timestamp":"2026-01-01T00:00:00Z","final_tree_head":{"sha256_root_hash":"x","tree_size":1}}},"temporal_interval":{"start_inclusive":"2026-01-01T00:00:00Z","end_exclusive":"2026-07-01T00:00:00Z"},"previous_operators":[{"name":"Old","end_time":"2025-01-01T00:00:00Z"}]}],"tiled_logs":[{"description":"b","log_id":"AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=","state":{"usable":{"timestamp":"2026-02-01T00:00:00Z"}}}]}]}`

func TestParseLogList(t *testing.T) {
	logs, err := ParseLogList([]byte(sampleList))
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 2 {
		t.Fatalf("got %d logs, want 2 (logs and tiled_logs)", len(logs))
	}
	var one ct.SHA256Hash
	for i := range one {
		one[i] = 1
	}
	info := logs[one]
	if info.State != "readonly" || !info.CurrentlyQualified() {
		t.Errorf("unexpected state %q", info.State)
	}
	if got := info.OperatorAt(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)); got != "Old" {
		t.Errorf("operator before end_time = %q, want Old", got)
	}
	if got := info.OperatorAt(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); got != "Op" {
		t.Errorf("operator after end_time = %q, want Op", got)
	}
	if info.ShardStart.IsZero() || info.ShardEnd.IsZero() {
		t.Error("temporal_interval was not parsed")
	}
	if !info.FrozenBefore(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error("an SCT after the read-only timestamp must count as issued after freezing")
	}
}

func TestParseLogListErrors(t *testing.T) {
	tests := map[string]string{
		"not json":         `{`,
		"short log id":     `{"operators":[{"name":"A","logs":[{"log_id":"AAAA","state":{"usable":{"timestamp":"2026-01-01T00:00:00Z"}}}]}]}`,
		"bad previous end": `{"operators":[{"name":"A","logs":[{"log_id":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","previous_operators":[{"name":"X","end_time":"nope"}]}]}]}`,
		"bad shard start":  `{"operators":[{"name":"A","logs":[{"log_id":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","temporal_interval":{"start_inclusive":"nope"}}]}]}`,
		"two states":       `{"operators":[{"name":"A","logs":[{"log_id":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","state":{"usable":{"timestamp":"2026-01-01T00:00:00Z"},"retired":{"timestamp":"2026-02-01T00:00:00Z"}}}]}]}`,
		"duplicate log id": `{"operators":[{"name":"A","logs":[{"log_id":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","state":{"usable":{"timestamp":"2026-01-01T00:00:00Z"}}}],"tiled_logs":[{"log_id":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","state":{"usable":{"timestamp":"2026-01-01T00:00:00Z"}}}]}]}`,
		"bad state time":   `{"operators":[{"name":"A","logs":[{"log_id":"AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE=","state":{"usable":{"timestamp":"nope"}}}]}]}`,
	}
	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseLogList([]byte(raw)); err == nil {
				t.Error("expected error")
			}
		})
	}
}
