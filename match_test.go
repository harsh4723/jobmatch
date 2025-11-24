package main

import "testing"

func TestScoreSkills(t *testing.T) {
	j := Job{Skills: []string{"go", "aws"}}
	s := ComputeScore(j, []string{"go"}, "", 0)
	if s != 10 {
		t.Fatal("expected 10")
	}
}

func TestScoreLocation(t *testing.T) {
	j := Job{Location: "NY"}
	s := ComputeScore(j, []string{}, "NY", 0)
	if s != 20 {
		t.Fatal("expected 20")
	}
}

func TestScoreSalaryPenalty(t *testing.T) {
	j := Job{MaxSalary: 100}
	s := ComputeScore(j, []string{}, "", 150)
	if s != -5 {
		t.Fatal("expected -5")
	}
}

func TestTiebreak(t *testing.T) {
	j := Job{Skills: []string{"go"}}
	s1 := ComputeScore(j, []string{"go"}, "", 0)
	s2 := ComputeScore(j, []string{"go"}, "", 0)
	if s1 != s2 {
		t.Fatal("tie scores mismatch")
	}
}
