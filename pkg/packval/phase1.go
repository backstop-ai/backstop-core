package packval

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"

	"github.com/backstop-ai/backstop-core/pkg/pack/engine"
)

var semverRe = regexp.MustCompile(`^\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.\-]+)?$`) // nosemgrep: go.core.no-global-mutable-state — compile-once immutable regexp, never reassigned

func RunStructural(pack *PackManifest, packDir string) *PhaseResult {
	res := &PhaseResult{
		Phase:  "phase1-structural",
		Status: "pass",
		Checks: 7, // yaml-parse, required-fields, valid-enums, file-existence, risk-class, engine-success-exit-codes, engine-scope-handoff
	}
	if pack == nil {
		res.Status = "fail"
		res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "manifest", Message: "manifest is nil"})
		return res
	}

	if pack.Name == "" {
		res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "required", Message: "name is required", ManifestPath: "name"})
	}
	if pack.Version == "" {
		res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "required", Message: "version is required", ManifestPath: "version"})
	} else if !semverRe.MatchString(pack.Version) {
		res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "version", Message: "version must be semver", ManifestPath: "version"})
	}
	// language is a REQUIRED documentation field, but the harness bakes NO
	// language-specific gate: a pack in ANY language validates (ISSUE-019 / DIR-014).
	// The retired go-only rejection made the harness structurally incapable of
	// validating a non-Go pack — a baked language assumption, now removed. The field
	// stays for docs; it is never used to reject a pack.
	if pack.Language == "" {
		res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "required", Message: "language is required", ManifestPath: "language"})
	}
	if pack.Archetype == "" {
		res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "required", Message: "archetype is required", ManifestPath: "archetype"})
	} else if pack.Archetype != "code" && pack.Archetype != "enforcement" && pack.Archetype != "recipes" {
		res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "archetype", Message: "invalid archetype", ManifestPath: "archetype"})
	}
	if len(pack.Content.Ruleset.Rules) == 0 && len(pack.Content.Scaffolds) == 0 && pack.Content.SDK == nil {
		res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "content", Message: "content is required", ManifestPath: "content"})
	}

	validRisk := map[string]bool{"security": true, "correctness": true, "style": true, "perf": true}
	for i, rule := range pack.Content.Ruleset.Rules {
		if src := rule.RuleSourcePath(); src != "" {
			if _, err := os.Stat(filepath.Join(packDir, src)); err != nil {
				res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "file-exists", Rule: rule.ID, Message: "referenced file not found", ManifestPath: "content.ruleset.rules[" + strconv.Itoa(i) + "]." + rule.RuleSourceManifestKey()})
			}
		}
		if rule.RiskClass == "" {
			res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "risk-class", Rule: rule.ID, Message: "missing risk_class"})
		} else if !validRisk[rule.RiskClass] {
			res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "risk-class", Rule: rule.ID, Message: "invalid risk_class"})
		}
		for _, claim := range rule.Claims {
			for _, f := range append(claim.Fixtures.Positive, claim.Fixtures.Negative...) {
				if _, err := os.Stat(filepath.Join(packDir, f.Path)); err != nil {
					res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "file-exists", Rule: rule.ID, Claim: claim.ID, Message: "fixture file not found"})
				}
			}
		}
		if rule.Validator != "" {
			if _, err := os.Stat(filepath.Join(packDir, rule.Validator)); err != nil {
				res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "file-exists", Rule: rule.ID, Message: "validator file not found"})
			}
		}
	}
	for _, s := range pack.Content.Scaffolds {
		if s.Path != "" {
			if _, err := os.Stat(filepath.Join(packDir, s.Path)); err != nil {
				res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "file-exists", Rule: s.ID, Message: "scaffold path not found"})
			}
		}
	}
	for _, tc := range pack.ToolConfig {
		if tc.ID != "" {
			if tc.RiskClass == "" {
				res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "risk-class", Rule: tc.ID, Message: "missing risk_class"})
			} else if !validRisk[tc.RiskClass] {
				res.Errors = append(res.Errors, ValidationError{Phase: res.Phase, Check: "risk-class", Rule: tc.ID, Message: "invalid risk_class"})
			}
		}
		// NOTE: tool_config.file intentionally excluded.
	}

	// Each engine's declared success_exit_codes is validated by the SAME authority
	// the gate's manifest decode uses (engine.ValidateSuccessExitCodes, ISSUE-207
	// D-4), so pack check and the gate cannot disagree about a declaration. packval
	// decodes engines straight into engine.EngineBinding; a non-integer value has
	// already failed that decode as a parse-manifest error.
	engineNames := make([]string, 0, len(pack.Engines))
	for name := range pack.Engines {
		engineNames = append(engineNames, name)
	}
	sort.Strings(engineNames)
	for _, name := range engineNames {
		if err := engine.ValidateSuccessExitCodes(pack.Engines[name].SuccessExitCodes); err != nil {
			res.Errors = append(res.Errors, ValidationError{
				Phase:        res.Phase,
				Check:        "engine-success-exit-codes",
				Message:      "engine " + name + ": " + err.Error(),
				ManifestPath: "engines." + name + ".success_exit_codes",
			})
		}
		// scope_handoff is project-wide only, through the SAME authority the gate's
		// manifest parse uses (engine.ValidateScopeHandoff, ISSUE-234). An unknown
		// value has already failed the decode as a parse-manifest error.
		if err := engine.ValidateScopeHandoff(pack.Engines[name]); err != nil {
			res.Errors = append(res.Errors, ValidationError{
				Phase:        res.Phase,
				Check:        "engine-scope-handoff",
				Message:      "engine " + name + ": " + err.Error(),
				ManifestPath: "engines." + name + ".scope_handoff",
			})
		}
	}

	if len(res.Errors) > 0 {
		res.Status = "fail"
	}
	return res
}
