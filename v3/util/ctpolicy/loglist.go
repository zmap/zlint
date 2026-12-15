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
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/zmap/zcrypto/x509/ct"
)

// LogList is a parsed Certificate Transparency log list in the Google v3 / Apple v5 JSON
// format. It is keyed by log ID.
type LogList map[ct.SHA256Hash]LogInfo

// LogInfo holds the fields of a log list entry that CT policies depend on.
type LogInfo struct {
	Operator string
	State    string
	// StateTime is when the log entered State. For a retired log it is the retirement time and
	// for a read-only log the time it was frozen.
	StateTime time.Time
	// ShardStart and ShardEnd bound the certificate expiry dates a temporally sharded log
	// accepts. A zero value means the bound is absent.
	ShardStart        time.Time
	ShardEnd          time.Time
	previousOperators []previousOperator
}

type previousOperator struct {
	name    string
	endTime time.Time
}

type rawLog struct {
	Description string `json:"description"`
	LogID       string `json:"log_id"`
	State       map[string]struct {
		Timestamp string `json:"timestamp"`
	} `json:"state"`
	TemporalInterval *struct {
		StartInclusive string `json:"start_inclusive"`
		EndExclusive   string `json:"end_exclusive"`
	} `json:"temporal_interval"`
	PreviousOperators []struct {
		Name    string `json:"name"`
		EndTime string `json:"end_time"`
	} `json:"previous_operators"`
}

type rawLogList struct {
	Operators []struct {
		Name      string   `json:"name"`
		Logs      []rawLog `json:"logs"`
		TiledLogs []rawLog `json:"tiled_logs"`
	} `json:"operators"`
}

// LoadLogList reads and parses a log list file.
func LoadLogList(path string) (LogList, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseLogList(raw)
}

// ParseLogList parses a log list in the Google v3 / Apple v5 JSON format.
func ParseLogList(raw []byte) (LogList, error) {
	var file rawLogList
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, err
	}
	logs := make(LogList)
	for _, op := range file.Operators {
		for _, group := range [][]rawLog{op.Logs, op.TiledLogs} {
			for _, l := range group {
				id, info, err := parseLog(op.Name, l)
				if err != nil {
					return nil, err
				}
				if _, duplicate := logs[id]; duplicate {
					return nil, fmt.Errorf("duplicate log_id %q", l.LogID)
				}
				logs[id] = info
			}
		}
	}
	return logs, nil
}

func parseTime(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, value)
}

func parseLog(operator string, l rawLog) (ct.SHA256Hash, LogInfo, error) {
	var id ct.SHA256Hash
	idBytes, err := base64.StdEncoding.DecodeString(l.LogID)
	if err != nil || len(idBytes) != len(id) {
		return id, LogInfo{}, fmt.Errorf("invalid log_id %q", l.LogID)
	}
	copy(id[:], idBytes)
	if len(l.State) > 1 {
		return id, LogInfo{}, fmt.Errorf("log %q has more than one state", l.Description)
	}
	info := LogInfo{Operator: operator}
	for state, attrs := range l.State {
		info.State = state
		if info.StateTime, err = parseTime(attrs.Timestamp); err != nil {
			return id, LogInfo{}, fmt.Errorf("invalid state timestamp for log %q: %w", l.Description, err)
		}
	}
	if l.TemporalInterval != nil {
		if info.ShardStart, err = parseTime(l.TemporalInterval.StartInclusive); err != nil {
			return id, LogInfo{}, fmt.Errorf("invalid start_inclusive for log %q: %w", l.Description, err)
		}
		if info.ShardEnd, err = parseTime(l.TemporalInterval.EndExclusive); err != nil {
			return id, LogInfo{}, fmt.Errorf("invalid end_exclusive for log %q: %w", l.Description, err)
		}
	}
	for _, p := range l.PreviousOperators {
		end, err := time.Parse(time.RFC3339, p.EndTime)
		if err != nil {
			return id, LogInfo{}, fmt.Errorf("invalid previous operator end_time for log %q: %w", l.Description, err)
		}
		info.previousOperators = append(info.previousOperators, previousOperator{name: p.Name, endTime: end})
	}
	sort.Slice(info.previousOperators, func(i, j int) bool {
		return info.previousOperators[i].endTime.Before(info.previousOperators[j].endTime)
	})
	return id, info, nil
}

// OperatorAt returns the operator that ran the log when an SCT was issued at sctTime.
func (l LogInfo) OperatorAt(sctTime time.Time) string {
	for _, p := range l.previousOperators {
		if sctTime.Before(p.endTime) {
			return p.name
		}
	}
	return l.Operator
}

// CurrentlyQualified reports whether the log is Qualified, Usable or ReadOnly.
func (l LogInfo) CurrentlyQualified() bool {
	return l.State == "qualified" || l.State == "usable" || l.State == "readonly"
}

// CountsAt reports whether an SCT issued at sctTime may count toward a policy: the log is
// currently qualified, or retired with the SCT predating the retirement.
func (l LogInfo) CountsAt(sctTime time.Time) bool {
	return l.CurrentlyQualified() || (l.State == "retired" && sctTime.Before(l.StateTime))
}

// InShardWindow reports whether notAfter falls inside the log's temporal shard window.
func (l LogInfo) InShardWindow(notAfter time.Time) bool {
	if !l.ShardStart.IsZero() && notAfter.Before(l.ShardStart) {
		return false
	}
	if !l.ShardEnd.IsZero() && !notAfter.Before(l.ShardEnd) {
		return false
	}
	return true
}

// FrozenBefore reports whether a read-only log issued an SCT after it was frozen, which
// indicates an operator failure.
func (l LogInfo) FrozenBefore(sctTime time.Time) bool {
	return l.State == "readonly" && !l.StateTime.IsZero() && sctTime.After(l.StateTime)
}
