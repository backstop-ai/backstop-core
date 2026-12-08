package validate_test

import (
	"os"
	"strings"
	"testing"
)

func TestSpecAuthorAgent_ContainsFollowsInstructions(t *testing.T) {
	data, err := os.ReadFile("../../.claude/agents/spec-author.md")
	if err != nil {
		t.Fatalf("cannot read spec-author agent file: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "follows") || !strings.Contains(content, "STD-LANG-NNN:RULE-ID") {
		t.Fatalf("spec-author agent missing follows field instructions")
	}
}

func TestSpecAuthorAgent_ContainsReviewQuestionsInstructions(t *testing.T) {
	data, err := os.ReadFile("../../.claude/agents/spec-author.md")
	if err != nil {
		t.Fatalf("cannot read spec-author agent file: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "Review Questions") || !strings.Contains(content, "adversarial") {
		t.Fatalf("spec-author agent missing review questions instructions")
	}
}

func TestSpecAuthorAgent_ContainsEscalationInstructions(t *testing.T) {
	data, err := os.ReadFile("../../.claude/agents/spec-author.md")
	if err != nil {
		t.Fatalf("cannot read spec-author agent file: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "DD-13") || !strings.Contains(content, "escalate") {
		t.Fatalf("spec-author agent missing DD-13 escalation instructions")
	}
}

func TestImplReviewerAgent_ContainsReviewQuestionsInstructions(t *testing.T) {
	data, err := os.ReadFile("../../.claude/agents/impl-reviewer.md")
	if err != nil {
		t.Fatalf("cannot read impl-reviewer agent file: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "Review Questions") || !strings.Contains(content, "code review") {
		t.Fatalf("impl-reviewer agent missing review questions instructions")
	}
}

func TestImplReviewerAgent_ContainsFollowsCheckInstructions(t *testing.T) {
	data, err := os.ReadFile("../../.claude/agents/impl-reviewer.md")
	if err != nil {
		t.Fatalf("cannot read impl-reviewer agent file: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "follows") || !strings.Contains(content, "standard rules") {
		t.Fatalf("impl-reviewer agent missing follows standard-rules checks")
	}
}

func TestAgentProfiles_ContainProductFitAndTestingPrinciples(t *testing.T) {
	profiles := []string{
		"../../.claude/agents/issue-reviewer.md",
		"../../.claude/agents/spec-reviewer.md",
		"../../.claude/agents/plan-reviewer.md",
		"../../.claude/agents/impl-reviewer.md",
		"../../.claude/agents/issue-author.md",
		"../../.claude/agents/spec-author.md",
		"../../.claude/agents/planner.md",
		"../../.claude/agents/implementer.md",
		"../../.github/agents/issue-reviewer.agent.md",
		"../../.github/agents/spec-reviewer.agent.md",
		"../../.github/agents/plan-reviewer.agent.md",
		"../../.github/agents/impl-reviewer.agent.md",
		"../../.github/agents/issue-author.agent.md",
		"../../.github/agents/spec-author.agent.md",
		"../../.github/agents/planner.agent.md",
		"../../.github/agents/implementer.agent.md",
	}
	required := []string{
		"Product-first, not point solutions",
		"No silent scaling or expiry cliffs",
		"Product actions belong in the product",
		"Failures must surface to the user",
		"Local verification of integration and wiring",
	}
	for _, path := range profiles {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("cannot read %s: %v", path, err)
			continue
		}
		content := string(data)
		for _, phrase := range required {
			if !strings.Contains(content, phrase) {
				t.Errorf("%s missing standing principle %q", path, phrase)
			}
		}
	}
}
