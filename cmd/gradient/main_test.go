package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEvaluateReadinessFixtures(t *testing.T) {
	if err := evaluateReadinessFixtures(filepath.Join("..", "..", "evals", "readiness-fixtures.json")); err != nil {
		t.Fatalf("evaluate readiness fixtures: %v", err)
	}
}

func TestEvaluateGradientQualityFixtures(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	repo := filepath.Clean(filepath.Join(wd, "..", ".."))
	if err := os.Chdir(repo); err != nil {
		t.Fatalf("chdir repo: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(wd)
	})
	results, err := evaluateGradientQualityFixtures("evals/gradient-quality-fixtures.json", "")
	if err != nil {
		t.Fatalf("evaluate quality fixtures: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("expected quality fixture results")
	}
}

func TestValidateSupplyChainReleaseDelayStandard(t *testing.T) {
	manifest := anymap{
		"policy_packs": []any{"security-defaults"},
		"supply_chain": anymap{
			"release_delay": anymap{
				"minimum_age_seconds": 259200,
				"scope":               []any{"direct_dependencies", "transitive_dependencies", "new_resolutions"},
				"enforcement":         "adapter_required",
				"exception_policy": anymap{
					"adapter":           "backlog.d",
					"required_fields":   []any{"owner", "reason", "expires_at", "approver", "risk"},
					"expiry_required":   true,
					"approval_required": true,
				},
				"evidence_required": []any{"locked dependency graph"},
			},
		},
	}
	if err := validateSupplyChainReleaseDelayStandard("standards/test.yaml", manifest); err != nil {
		t.Fatalf("valid release-delay standard rejected: %v", err)
	}

	delete(obj(obj(manifest["supply_chain"])["release_delay"]), "evidence_required")
	if err := validateSupplyChainReleaseDelayStandard("standards/test.yaml", manifest); err == nil {
		t.Fatalf("expected missing evidence contract to fail")
	}
}

func TestValidateSupplyChainReleaseDelayProfile(t *testing.T) {
	profile := anymap{
		"standards": anymap{"policy_packs": []any{"security-defaults"}},
		"policy": anymap{
			"supply_chain": anymap{
				"package_manager":             "deployment_defined",
				"lockfile":                    "required",
				"frozen_installs":             "required",
				"lifecycle_scripts":           "reviewed",
				"minimum_release_age_seconds": 259200,
				"release_age_exceptions":      []any{},
			},
		},
	}
	if err := validateSupplyChainReleaseDelayProfile("profiles/test.yaml", profile); err != nil {
		t.Fatalf("valid release-delay profile rejected: %v", err)
	}

	obj(obj(profile["policy"])["supply_chain"])["minimum_release_age_seconds"] = 0
	if err := validateSupplyChainReleaseDelayProfile("profiles/test.yaml", profile); err == nil {
		t.Fatalf("expected non-positive release age to fail")
	}
}

func TestWriteManagedBlockPreservesUserText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "AGENTS.md")
	original := "# User Guidance\n\nKeep this line.\n"
	mustWriteFile(t, path, []byte(original))

	first := "BEGIN GRADIENT MANAGED BLOCK\nfirst\nEND GRADIENT MANAGED BLOCK\n"
	if err := writeManagedBlock(path, first); err != nil {
		t.Fatalf("write first managed block: %v", err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read first managed block: %v", err)
	}
	if !strings.Contains(string(body), "Keep this line.") || !strings.Contains(string(body), "first") {
		t.Fatalf("managed block did not preserve user text and insert block:\n%s", string(body))
	}

	second := "BEGIN GRADIENT MANAGED BLOCK\nsecond\nEND GRADIENT MANAGED BLOCK\n"
	if err := writeManagedBlock(path, second); err != nil {
		t.Fatalf("replace managed block: %v", err)
	}
	body, err = os.ReadFile(path)
	if err != nil {
		t.Fatalf("read replaced managed block: %v", err)
	}
	text := string(body)
	if strings.Contains(text, "first") || !strings.Contains(text, "second") || !strings.Contains(text, "Keep this line.") {
		t.Fatalf("managed block replacement failed:\n%s", text)
	}
}

func TestWriteGlobalConfigUpdatesCoreRootAndPreservesSettings(t *testing.T) {
	oldRoot := root
	root = "/new/gradient"
	t.Cleanup(func() { root = oldRoot })

	path := filepath.Join(t.TempDir(), "config.yaml")
	mustWriteFile(t, path, []byte("default_profile: enterprise\ncore_root: /old/gradient\ncustom_flag: keep\n"))

	if err := writeGlobalConfig(path); err != nil {
		t.Fatalf("write global config: %v", err)
	}

	var config anymap
	if err := readYAML(path, &config); err != nil {
		t.Fatalf("read global config: %v", err)
	}
	if got := asString(config["core_root"]); got != "/new/gradient" {
		t.Fatalf("core_root = %q, want updated root", got)
	}
	if got := asString(config["default_profile"]); got != "enterprise" {
		t.Fatalf("default_profile = %q, want preserved", got)
	}
	if got := asString(config["custom_flag"]); got != "keep" {
		t.Fatalf("custom_flag = %q, want preserved", got)
	}
}

func TestAssessReadinessAndRouteRemediations(t *testing.T) {
	repo := t.TempDir()
	mustWriteFile(t, filepath.Join(repo, "gradient.yaml"), []byte("name: fixture\n"))
	mustWriteFile(t, filepath.Join(repo, "README.md"), []byte("# Fixture\n"))
	mustWriteFile(t, filepath.Join(repo, ".gradient", "harness", "resolution.json"), []byte(`{"id":"fixture"}`))
	mustWriteFile(t, filepath.Join(repo, "backlog.d", ".keep"), []byte(""))

	report, err := assessReadiness(repo)
	if err != nil {
		t.Fatalf("assess readiness: %v", err)
	}
	if got, want := len(report.Categories), 10; got != want {
		t.Fatalf("categories = %d, want %d", got, want)
	}
	if report.Rubric.RequiredWeight <= report.Rubric.OptionalWeight {
		t.Fatalf("expected required weight > optional weight, got required=%v optional=%v", report.Rubric.RequiredWeight, report.Rubric.OptionalWeight)
	}
	if report.Overall.Score >= 100 {
		t.Fatalf("expected non-perfect score for sparse fixture, got %d", report.Overall.Score)
	}
	if len(report.Remediations) == 0 {
		t.Fatalf("expected remediations for sparse fixture")
	}

	created, err := routeReadinessRemediations(repo, report, time.Date(2026, 5, 18, 17, 5, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("route readiness remediations: %v", err)
	}
	if len(created) == 0 {
		t.Fatalf("expected routed backlog items")
	}

	body, err := os.ReadFile(created[0])
	if err != nil {
		t.Fatalf("read routed work item: %v", err)
	}
	if !strings.Contains(string(body), "## Readiness Source") {
		t.Fatalf("routed item missing readiness source section: %s", created[0])
	}
}

func mustWriteFile(t *testing.T, path string, body []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
