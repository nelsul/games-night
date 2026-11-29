package main

import (
	"strings"
	"testing"
)

func TestNewRoomCode(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 500; i++ {
		code, err := newRoomCode()
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := normalizeCode(code); !ok || got != code {
			t.Fatalf("generated code %q does not normalize to itself", code)
		}
		seen[code] = true
	}
	if len(seen) < 450 {
		t.Fatalf("too many repeated codes: %d unique of 500", len(seen))
	}
}

func TestNormalizeCode(t *testing.T) {
	cases := map[string]string{
		"kx7q":   "KX7Q",
		" KX7Q ": "KX7Q",
		"KX7":    "",
		"KX7QQ":  "",
		"KX0Q":   "", // 0 is not in the alphabet (looks like O)
		"KXIQ":   "", // I is not in the alphabet (looks like 1)
		"KX-Q":   "",
	}
	for in, want := range cases {
		got, ok := normalizeCode(in)
		if want == "" && ok {
			t.Errorf("normalizeCode(%q) = %q, want invalid", in, got)
		}
		if want != "" && (!ok || got != want) {
			t.Errorf("normalizeCode(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	if strings.ContainsAny(codeAlphabet, "01IOL") {
		t.Fatal("alphabet has confusable characters")
	}
}

func TestCleanMessage(t *testing.T) {
	if got, ok := cleanMessage("  oi\r\n\n\n\n gente  "); !ok || got != "oi\n\n gente" {
		t.Errorf("got %q, %v", got, ok)
	}
	if _, ok := cleanMessage(" \n "); ok {
		t.Error("blank message accepted")
	}
	if _, ok := cleanMessage(strings.Repeat("é", 301)); ok {
		t.Error("301 characters accepted")
	}
	if _, ok := cleanMessage(strings.Repeat("é", 300)); !ok {
		t.Error("300 characters rejected")
	}
}
