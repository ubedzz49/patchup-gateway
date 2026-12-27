package main

import "testing"

func TestEnvFloat(t *testing.T) {
	t.Setenv("X_RATE", "")
	if envFloat("X_RATE", 120) != 120 {
		t.Fatal("unset should fall back")
	}
	t.Setenv("X_RATE", "abc")
	if envFloat("X_RATE", 120) != 120 {
		t.Fatal("invalid should fall back")
	}
	t.Setenv("X_RATE", "-3")
	if envFloat("X_RATE", 120) != 120 {
		t.Fatal("negative should fall back")
	}
	t.Setenv("X_RATE", "1000")
	if envFloat("X_RATE", 120) != 1000 {
		t.Fatal("valid value should be used")
	}
}
