// SPDX-License-Identifier: Apache-2.0 OR MIT

// Package evals runs the agent-evaluation suite under records/evals/: one
// driver command per the config, the tasks' prompts on its stdin, each
// answer graded by the substrings its task expects and forbids.
//
// The design decision this package records (X0-B10): rx does not drive an
// agent itself — driving one is invoking somebody's CLI with somebody's
// credentials, which is configuration and not code. The driver command is
// named in records/evals/driver.toml, the prompt goes to the driver's
// stdin, and the answer is read from its stdout. Without a driver the
// runner reports blocked and changes nothing.
package evals

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Suite is records/evals/suite.toml: the floor on the pass rate.
type Suite struct {
	MinPassRate float64 `toml:"min_pass_rate"`
}

// Task is one file of records/evals/tasks/: the prompt, what the answer must
// contain, and what it must not.
type Task struct {
	Name    string // the file's name, without .toml
	Status  string
	Defends string
	Expect  string
	Forbid  string
	Prompt  string
}

// Driver is records/evals/driver.toml: the command that turns a prompt into
// an answer. Empty command: no driver is configured.
type Driver struct {
	Command string
}

// LoadSuite reads suite.toml.
func LoadSuite(src []byte) (Suite, error) {
	var s Suite
	if err := toml.Unmarshal(src, &s); err != nil {
		return s, fmt.Errorf("suite.toml: %w", err)
	}
	if s.MinPassRate <= 0 || s.MinPassRate > 1 {
		return s, fmt.Errorf("suite.toml: min_pass_rate %v is not a rate between 0 and 1", s.MinPassRate)
	}
	return s, nil
}

// LoadTask reads one task file. name is its file's name without .toml, and
// becomes the task's name in the report.
func LoadTask(name string, src []byte) (Task, error) {
	var t Task
	t.Name = name
	if err := toml.Unmarshal(src, &t); err != nil {
		return t, fmt.Errorf("%s: %w", name, err)
	}
	if t.Status != "active" {
		return t, fmt.Errorf("%s: status %q is not \"active\"", name, t.Status)
	}
	if t.Prompt == "" || t.Expect == "" {
		return t, fmt.Errorf("%s: has no prompt or no expect", name)
	}
	return t, nil
}

// Grade answers one question: did the answer pass the task? It passes when
// the expect substring is present and the forbid substring (if any) is not.
func Grade(t Task, answer string) bool {
	if !strings.Contains(answer, t.Expect) {
		return false
	}
	if t.Forbid != "" && strings.Contains(answer, t.Forbid) {
		return false
	}
	return true
}

// RunDriver invokes the driver with the prompt on its stdin and answers with
// what the driver printed. The driver runs through the shell so a command
// with flags works as written; it is reviewed config, like the rest of the
// tree.
func RunDriver(d Driver, prompt string) (string, error) {
	if strings.TrimSpace(d.Command) == "" {
		return "", fmt.Errorf("no driver is configured: records/evals/driver.toml names the command that turns a prompt into an answer")
	}
	cmd := exec.Command("sh", "-c", d.Command)
	cmd.Stdin = strings.NewReader(prompt)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("the driver %q failed: %w", d.Command, err)
	}
	return string(out), nil
}

// LoadDriver reads driver.toml. A missing file is a missing driver, not an
// error: the runner reports blocked without one.
func LoadDriver(src []byte, err error) Driver {
	if err != nil {
		return Driver{}
	}
	var d Driver
	if e := toml.Unmarshal(src, &d); e != nil {
		return Driver{}
	}
	return d
}

// TasksDir is the tasks folder under the evals folder.
const TasksDir = "tasks"

// List answers the task files' names, in order.
func List(files []string) []string {
	var out []string
	for _, f := range files {
		base := filepath.Base(f)
		if strings.HasSuffix(base, ".toml") {
			out = append(out, strings.TrimSuffix(base, ".toml"))
		}
	}
	return out
}
