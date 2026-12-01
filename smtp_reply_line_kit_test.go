package smtp_reply_line_kit

import (
	"reflect"
	"testing"
)

func TestParseSingleLine(t *testing.T) {
	got, err := Parse("250 OK")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Reply{Code: 250, Message: "OK", Lines: []string{"OK"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseMultiline(t *testing.T) {
	got, err := Parse("250-first\r\n250-second\r\n250 third")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Reply{
		Code:    250,
		Message: "third",
		Lines:   []string{"first", "second", "third"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseTrailingNewline(t *testing.T) {
	got, err := Parse("220 ready\r\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Reply{Code: 220, Message: "ready", Lines: []string{"ready"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseEmptyMessage(t *testing.T) {
	got, err := Parse("250 ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Reply{Code: 250, Message: "", Lines: []string{""}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"empty input", ""},
		{"only newline", "\r\n"},
		{"too short", "25"},
		{"non numeric code", "2a0 OK"},
		{"invalid separator", "250:OK"},
		{"inconsistent codes", "250-a\r\n251 b"},
		{"continuation after final", "250-a\r\n250 b\r\n250-c"},
		{"ends with continuation", "250-a\r\n250-b"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(tc.raw)
			if err == nil {
				t.Fatalf("expected error for %q, got nil", tc.raw)
			}
		})
	}
}

func TestParsePreservesLeadingSpaceInText(t *testing.T) {
	// The separator is a single byte after the code; any further spaces are
	// part of the message and must survive.
	got, err := Parse("250  two spaces")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Reply{Code: 250, Message: " two spaces", Lines: []string{" two spaces"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
