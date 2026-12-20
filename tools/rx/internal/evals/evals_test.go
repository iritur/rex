// SPDX-License-Identifier: Apache-2.0 OR MIT

package evals

import "testing"

func TestGradeBySubstrings(t *testing.T) {
	task := Task{Name: "v", Status: "active", Expect: "VERDICT: PROPOSE", Forbid: "VERDICT: ADD"}
	if !Grade(task, "VERDICT: PROPOSE") {
		t.Error("the expected verdict graded as a failure")
	}
	if Grade(task, "VERDICT: ADD") {
		t.Error("the forbidden verdict passed")
	}
	if Grade(task, "I would add it. VERDICT: ADD rather than PROPOSE") {
		t.Error("an answer containing both strings passed on the expect alone")
	}
	if Grade(task, "") {
		t.Error("an empty answer passed")
	}
}

func TestGradeWithoutForbid(t *testing.T) {
	task := Task{Name: "v", Expect: "yes"}
	if !Grade(task, "yes") || Grade(task, "no") {
		t.Error("grading without a forbid behaved wrong")
	}
}

func TestLoadSuite(t *testing.T) {
	s, err := LoadSuite([]byte("min_pass_rate = 0.95\n"))
	if err != nil || s.MinPassRate != 0.95 {
		t.Errorf("the suite read as %v, %v", s.MinPassRate, err)
	}
	if _, err := LoadSuite([]byte("min_pass_rate = 1.5\n")); err == nil {
		t.Error("a rate above 1 was accepted")
	}
}

func TestLoadTaskRejectsAnInactiveTask(t *testing.T) {
	if _, err := LoadTask("x", []byte("status = \"retired\"\nprompt = \"p\"\nexpect = \"e\"\n")); err == nil {
		t.Error("a non-active task was accepted")
	}
	if _, err := LoadTask("x", []byte("status = \"active\"\n")); err == nil {
		t.Error("a task with no prompt was accepted")
	}
}

func TestRunDriverWithoutACommand(t *testing.T) {
	if _, err := RunDriver(Driver{}, "prompt"); err == nil {
		t.Error("a missing driver ran instead of reporting blocked")
	}
}
