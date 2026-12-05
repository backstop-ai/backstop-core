package backstopcore_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// captureSourceCreatePath is the capture-origin note whose line 10 once named
// a downstream project's org-qualified repository path.
const captureSourceCreatePath = "pkg/recipe/testdata/captured/CAPTURE-SOURCE-create.md"

// downstreamPrivacySkips names the entries the downstream-privacy walk does
// not enter. Each key is matched against the path RELATIVE TO THE SCAN ROOT,
// never against a basename: nested fixture trees such as
// cmd/backstop/testdata/go-toolchain/.backstop/ are tracked and must be walked.
func downstreamPrivacySkips() map[string]struct{} {
	return map[string]struct{}{
		".git":             {},
		".backstop":        {},
		"bin":              {},
		"dist":             {},
		"node_modules":     {},
		"cover.out":        {},
		"gate-report.json": {},
		"ast-grep.zip":     {},
	}
}

// downstreamProjectName assembles the downstream project's name from neutral
// fragments so no forbidden literal appears in this file.
func downstreamProjectName(separator string) string {
	return "third" + separator + "shift"
}

// downstreamOrgCoordinate assembles the private org coordinate from neutral
// fragments so no forbidden literal appears in this file.
func downstreamOrgCoordinate() string {
	return "bc" + "labs" + "-ai"
}

// downstreamPrivacyPatterns returns the two forbidden pattern families: (a) the
// downstream project name with an optional [ _.-] separator, and (b) the
// private org coordinate. Both are case-insensitive. They are compiled per call
// so the package holds no mutable state.
func downstreamPrivacyPatterns() []*regexp.Regexp {
	return []*regexp.Regexp{
		regexp.MustCompile("(?i)" + downstreamProjectName("[ _.-]?")),
		regexp.MustCompile("(?i)" + regexp.QuoteMeta(downstreamOrgCoordinate())),
	}
}

func matchesDownstreamPrivacyPattern(content []byte, patterns []*regexp.Regexp) bool {
	for _, pattern := range patterns {
		if pattern.Match(content) {
			return true
		}
	}
	return false
}

// scanTreeForDownstreamProjectRefs walks root and returns the sorted,
// slash-separated root-relative paths of regular files whose bytes match either
// forbidden pattern family. Untracked files are scanned like tracked ones.
func scanTreeForDownstreamProjectRefs(root string) ([]string, error) {
	skips := downstreamPrivacySkips()
	patterns := downstreamPrivacyPatterns()
	offenders := []string{}

	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("walk %s: %w", path, err)
		}

		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return fmt.Errorf("relativize %s: %w", path, relErr)
		}
		rel = filepath.ToSlash(rel)

		if _, skip := skips[rel]; skip {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}

		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return fmt.Errorf("read %s: %w", path, readErr)
		}
		if matchesDownstreamPrivacyPattern(content, patterns) {
			offenders = append(offenders, rel)
		}
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("scan %s: %w", root, walkErr)
	}

	sort.Strings(offenders)
	return offenders, nil
}

// TestPublicRepo_NoDownstreamProjectReferences walks the live tree and asserts
// no file names the downstream project or its private org coordinate. Every
// offender is reported. (CLM-001, CLM-003, CLM-004)
func TestPublicRepo_NoDownstreamProjectReferences(t *testing.T) {
	offenders, err := scanTreeForDownstreamProjectRefs(repoRoot)
	if err != nil {
		t.Fatalf("scanning repo root: %v", err)
	}
	if len(offenders) > 0 {
		t.Errorf("%d file(s) reference the downstream project or its private org coordinate:\n  %s",
			len(offenders), strings.Join(offenders, "\n  "))
	}
}

// TestPublicRepo_CaptureSourceCreateCleanAndFixturesIntact asserts the capture
// note keeps its public fixture names, carries the neutral replacement phrase
// and no forbidden token, and that the captured fixture bytes are unchanged.
// (CLM-001, CLM-003)
func TestPublicRepo_CaptureSourceCreateCleanAndFixturesIntact(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(captureSourceCreatePath)))
	if err != nil {
		t.Fatalf("read %s: %v", captureSourceCreatePath, err)
	}
	content := string(data)

	for _, want := range []string{"bclabs-portal", "~/src/projects/bclabs-portal", "a downstream project"} {
		if !strings.Contains(content, want) {
			t.Errorf("%s: missing %q", captureSourceCreatePath, want)
		}
	}
	for i, pattern := range downstreamPrivacyPatterns() {
		if loc := pattern.FindStringIndex(content); loc != nil {
			t.Errorf("%s: matches forbidden pattern family %d at byte offset %d",
				captureSourceCreatePath, i, loc[0])
		}
	}

	digests := []struct {
		path string
		want string
	}{
		{"pkg/recipe/testdata/captured/create/payload.expected.json", "978e7bc19e83d15b707743e299bec3356b964ba5990d2110d7d665b60f2d551a"},
		{"pkg/recipe/testdata/captured/merge/unsupported-target.md", "95cc8b748cc0310f2715c0b5b03412aded4c259049889e004078d5dcd99aff57"},
	}
	for _, digest := range digests {
		fixture, readErr := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(digest.path)))
		if readErr != nil {
			t.Errorf("read %s: %v", digest.path, readErr)
			continue
		}
		sum := sha256.Sum256(fixture)
		if got := hex.EncodeToString(sum[:]); got != digest.want {
			t.Errorf("%s: sha256 = %s, want %s", digest.path, got, digest.want)
		}
	}
}

func writeScanFixture(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func assertScanResult(t *testing.T, root string, want []string) {
	t.Helper()
	got, err := scanTreeForDownstreamProjectRefs(root)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("scan result = %q, want %q", got, want)
	}
}

// TestPublicRepo_DownstreamPrivacyScannerCatchesVariants drives the scanner
// against temporary trees: every case/separator variant of the downstream
// project name and the private org coordinate is caught, the legitimate public
// names are not, and skips are anchored to the scan root. (CLM-002, CLM-003)
func TestPublicRepo_DownstreamPrivacyScannerCatchesVariants(t *testing.T) {
	canonical := "Third" + "Shift"
	org := downstreamOrgCoordinate()
	pocSlug := downstreamProjectName("") + "-poc"

	preFixIssue237 := "## " + canonical + " consumer side (a note, not a plan)\n\n" +
		"Its cloud gate machines (`" + org + "/" + pocSlug + "`) would need somewhere to keep the cache.\n"
	cleanIssue237 := "## Downstream project consumer side (a note, not a plan)\n\n" +
		"Its cloud gate machines would need somewhere to keep the cache.\n"
	preFixIssue205 := "  from `" + org + "/bclabs-design-system`'s `typography-restraint` and\n" +
		"  `palette-adherence` rules, firing against that one generated CSS file.\n"
	cleanIssue205 := "  from a downstream design-system pack's `typography-restraint` and\n" +
		"  `palette-adherence` rules, firing against that one generated CSS file.\n"

	cases := []struct {
		name    string
		content string
		caught  bool
	}{
		{"canonical mixed case", "reported by " + canonical + " during review", true},
		{"all lowercase", "reported by " + downstreamProjectName("") + " during review", true},
		{"all uppercase", "reported by " + strings.ToUpper(downstreamProjectName("")), true},
		{"hyphen separated", "reported by " + downstreamProjectName("-"), true},
		{"space separated", "reported by " + "Third" + " " + "Shift", true},
		{"dot separated", "reported by " + downstreamProjectName("."), true},
		{"underscore separated", "reported by " + downstreamProjectName("_"), true},
		{"poc suffixed slug", "branch " + pocSlug + "-issue-201-base", true},
		{"bare org coordinate", "owned by " + org, true},
		{"uppercase org coordinate", "owned by " + strings.ToUpper(org), true},
		{"org qualified repo path", "`" + org + "/bclabs-portal`", true},
		{"pre-fix ISSUE-237 shape", preFixIssue237, true},
		{"pre-fix ISSUE-205 shape", preFixIssue205, true},
		{"cleaned ISSUE-237 shape", cleanIssue237, false},
		{"cleaned ISSUE-205 shape", cleanIssue205, false},
		{"bclabs-portal", "Capture origin project: **bclabs-portal** (`~/src/projects/bclabs-portal`)", false},
		{"bclabs-brief-builder", "consumer bclabs-brief-builder", false},
		{"neutral replacement phrase", "a downstream project) — the go-live capture", false},
		{"third-party", "a third-party dependency", false},
		{"bitshift", "a bitshift operator", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeScanFixture(t, root, "docs/sample.md", tc.content)
			writeScanFixture(t, root, "README.md", "clean neighbour file\n")
			want := []string{}
			if tc.caught {
				want = []string{"docs/sample.md"}
			}
			assertScanResult(t, root, want)
		})
	}

	offender := "owned by " + org + "\n"

	t.Run("root-level skips are not reported", func(t *testing.T) {
		root := t.TempDir()
		for _, dir := range []string{".git", ".backstop", "bin", "dist", "node_modules"} {
			writeScanFixture(t, root, dir+"/nested/file.txt", offender)
		}
		for _, file := range []string{"cover.out", "gate-report.json", "ast-grep.zip"} {
			writeScanFixture(t, root, file, offender)
		}
		writeScanFixture(t, root, "README.md", "clean\n")
		assertScanResult(t, root, []string{})
	})

	t.Run("nested entries sharing a skip name are reported", func(t *testing.T) {
		root := t.TempDir()
		want := []string{}
		for _, dir := range []string{".git", ".backstop", "bin", "dist", "node_modules"} {
			rel := "cmd/testdata/" + dir + "/file.txt"
			writeScanFixture(t, root, rel, offender)
			want = append(want, rel)
		}
		for _, file := range []string{"cover.out", "gate-report.json", "ast-grep.zip"} {
			rel := "sub/" + file
			writeScanFixture(t, root, rel, offender)
			want = append(want, rel)
		}
		sort.Strings(want)
		assertScanResult(t, root, want)
	})

	t.Run("root-level and nested skip names side by side", func(t *testing.T) {
		root := t.TempDir()
		writeScanFixture(t, root, ".backstop/packs/file.txt", offender)
		writeScanFixture(t, root, "cmd/backstop/testdata/go-toolchain/.backstop/packs/file.txt", offender)
		writeScanFixture(t, root, "issues/ISSUE-237.issue.md", preFixIssue237)
		writeScanFixture(t, root, "issues/ISSUE-205.issue.md", cleanIssue205)
		assertScanResult(t, root, []string{
			"cmd/backstop/testdata/go-toolchain/.backstop/packs/file.txt",
			"issues/ISSUE-237.issue.md",
		})
	})

	t.Run("missing root is a wrapped error", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "absent")
		got, err := scanTreeForDownstreamProjectRefs(missing)
		if err == nil {
			t.Fatalf("scan of missing root returned %q and no error", got)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("scan error %v does not wrap fs.ErrNotExist", err)
		}
		if !strings.Contains(err.Error(), missing) {
			t.Errorf("scan error %v does not name the path %s", err, missing)
		}
	})
}
