package main

import "testing"

func TestShouldRunInProcessWorker(t *testing.T) {
	if shouldRunInProcessWorker(false, false) {
		t.Fatal("expected false when both flag and env are false")
	}
	if !shouldRunInProcessWorker(true, false) {
		t.Fatal("expected true when CLI flag is set")
	}
	if !shouldRunInProcessWorker(false, true) {
		t.Fatal("expected true when config env is set")
	}
	if !shouldRunInProcessWorker(true, true) {
		t.Fatal("expected true when both flag and env are set")
	}
}
