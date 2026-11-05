package engine

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestParseScopeHandoff_RejectsUnknown covers the scope_handoff spelling parser
// (ISSUE-234 CLM-001): the empty spelling is "no handoff", "file" resolves, and
// every other spelling fails loud naming the value and the allowed set. It also
// covers the YAML decode and the project-wide requirement.
func TestParseScopeHandoff_RejectsUnknown(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want ScopeHandoff
	}{
		{"", ScopeHandoffNone},
		{"file", ScopeHandoffFile},
	} {
		got, err := ParseScopeHandoff(tc.in)
		if err != nil {
			t.Errorf("ParseScopeHandoff(%q) error: %v", tc.in, err)
		}
		if got != tc.want {
			t.Errorf("ParseScopeHandoff(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	for _, bad := range []string{"files", "File", " file", "argv", "diff"} {
		_, err := ParseScopeHandoff(bad)
		if err == nil {
			t.Errorf("ParseScopeHandoff(%q) should fail loud", bad)
			continue
		}
		if !strings.Contains(err.Error(), "scope_handoff") || !strings.Contains(err.Error(), "file") {
			t.Errorf("ParseScopeHandoff(%q) error %q should name scope_handoff and the allowed value", bad, err)
		}
		if !strings.Contains(err.Error(), bad) {
			t.Errorf("ParseScopeHandoff(%q) error %q should name the rejected value", bad, err)
		}
	}

	t.Run("yaml", func(t *testing.T) {
		var ok struct {
			H ScopeHandoff `yaml:"scope_handoff"`
		}
		if err := yaml.Unmarshal([]byte("scope_handoff: file\n"), &ok); err != nil {
			t.Fatalf("decoding scope_handoff: file: %v", err)
		}
		if ok.H != ScopeHandoffFile {
			t.Errorf("decoded %q, want %q", ok.H, ScopeHandoffFile)
		}
		var bad struct {
			H ScopeHandoff `yaml:"scope_handoff"`
		}
		if err := yaml.Unmarshal([]byte("scope_handoff: bogus\n"), &bad); err == nil {
			t.Error("decoding scope_handoff: bogus should fail")
		}
		if err := yaml.Unmarshal([]byte("scope_handoff: [file]\n"), &bad); err == nil {
			t.Error("decoding a non-string scope_handoff should fail")
		}
	})

	t.Run("requires project-wide and a command", func(t *testing.T) {
		withHandoff := func(kind ScopeKind, mode InputMode, command string, h ScopeHandoff) EngineBinding {
			return EngineBinding{ScopeKind: kind, InputMode: mode, Command: command, ScopeHandoff: h}
		}
		if err := ValidateScopeHandoff(withHandoff(ScopeKindProjectWide, InputModeNone, "tool run", ScopeHandoffFile)); err != nil {
			t.Errorf("project-wide + command + file: %v", err)
		}
		for _, kind := range []ScopeKind{ScopeKindFileArgs, ScopeKindDependencyMapped} {
			err := ValidateScopeHandoff(withHandoff(kind, InputModeNone, "tool run", ScopeHandoffFile))
			if err == nil || !strings.Contains(err.Error(), "project-wide") {
				t.Errorf("scope kind %v + file: got %v, want an error naming project-wide", kind, err)
			}
		}
		err := ValidateScopeHandoff(withHandoff(ScopeKindProjectWide, InputModeNone, "", ScopeHandoffFile))
		if err == nil || !strings.Contains(err.Error(), "command") {
			t.Errorf("a validator-driven engine (input_mode none, no command) + file: got %v, want an error naming the command", err)
		}
		for _, kind := range []ScopeKind{ScopeKindFileArgs, ScopeKindProjectWide, ScopeKindDependencyMapped} {
			if err := ValidateScopeHandoff(withHandoff(kind, InputModeNone, "", ScopeHandoffNone)); err != nil {
				t.Errorf("scope kind %v without a handoff: %v", kind, err)
			}
		}
	})
}
