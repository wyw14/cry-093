package tasks

import (
	"testing"
	"time"
)

func TestTaskLifecycleRejectsIllegalTransitions(t *testing.T) {
	now := time.Date(2026, 8, 24, 1, 0, 0, 0, time.UTC)
	task, err := NewTask("t1", "u1", "repair", "fix tap", "district-a", now.Add(time.Hour), 60, 5, 2, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := task.Complete(); err == nil {
		t.Fatal("expected illegal transition")
	}
	if err := task.Invite("u2", "o1"); err != nil {
		t.Fatal(err)
	}
	if err := task.Schedule(); err != nil {
		t.Fatal(err)
	}
	if err := task.StartWork(); err != nil {
		t.Fatal(err)
	}
	if err := task.PauseWork(); err != nil {
		t.Fatal(err)
	}
	if err := task.ResumeWork(); err != nil {
		t.Fatal(err)
	}
	if err := task.Complete(); err != nil {
		t.Fatal(err)
	}
	if task.End() != now.Add(time.Hour+time.Hour) {
		t.Fatalf("unexpected end %s", task.End())
	}
}
