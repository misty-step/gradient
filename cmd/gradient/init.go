package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

func cmdInit(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "system":
			if len(args) != 1 {
				return errors.New("usage: gradient init system")
			}
			return cmdInstallGlobal()
		case "repo":
			return cmdInitRepo(args[1:], "harness")
		}
	}
	return cmdInitRepo(args, "evidence")
}

func cmdInitRepo(args []string, defaultLevel string) error {
	profile, target := "solo-frontier", ""
	level, tailorMode := defaultLevel, "fast"
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--profile" && i+1 < len(args):
			profile, i = args[i+1], i+1
		case args[i] == "--level" && i+1 < len(args):
			level, i = args[i+1], i+1
		case args[i] == "--tailor" && i+1 < len(args):
			tailorMode, i = args[i+1], i+1
		case strings.HasPrefix(args[i], "--"):
			return fmt.Errorf("unknown init option: %s", args[i])
		default:
			target = args[i]
		}
	}
	if target == "" {
		target = "."
	}
	if !validInitLevel(level) {
		return fmt.Errorf("unknown init level %q", level)
	}
	if !in(tailorMode, "none", "fast") {
		return fmt.Errorf("unknown tailor mode %q", tailorMode)
	}
	out, err := exec.Command("git", "-C", target, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return fmt.Errorf("target must be a git repository: %s", target)
	}
	targetRoot := strings.TrimSpace(string(out))
	fmt.Println("resolved git worktree root:", targetRoot)
	scan := scanRepository(targetRoot)
	dirs := []string{".gradient/harness", ".gradient/init", ".gradient/evals"}
	if initLevelAtLeast(level, "work") {
		dirs = append(dirs, "backlog.d/_done")
	}
	if initLevelAtLeast(level, "evidence") {
		dirs = append(dirs, ".gradient/context", ".gradient/evidence", ".gradient/feedback", ".gradient/policy", ".gradient/runs", "examples/golden-workflows", "scripts/lib")
	}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(targetRoot, d), 0o755); err != nil {
			return err
		}
	}
	useExistingHarness := asString(scan["harness_strategy"]) == "adopt-existing"
	harnessDirs := []string{".agents/skills", ".agents/agents", ".claude/agents", ".codex/agents", ".claude/skills", ".codex/skills", ".pi/skills", "harness"}
	if initLevelAtLeast(level, "evidence") {
		harnessDirs = append(harnessDirs, "schemas", "profiles", "standards", "evals", "cmd")
	}
	for _, d := range harnessDirs {
		if useExistingHarness && isDefaultHarnessPayload(d) {
			continue
		}
		if exists(d) {
			if err := copyDirMergeNew(d, filepath.Join(targetRoot, d)); err != nil {
				return err
			}
		}
	}
	files := []string{"gradient.yaml", "gradient.yaml.example"}
	if initLevelAtLeast(level, "evidence") {
		files = append(files, "go.mod", "go.sum", "bin/gradient")
	}
	for _, f := range files {
		if exists(f) {
			dst := filepath.Join(targetRoot, f)
			if err := copyFileNew(f, dst, 0o755); err != nil {
				return err
			}
		}
	}
	if initLevelAtLeast(level, "evidence") {
		if err := copyDirOverwrite("scripts", filepath.Join(targetRoot, "scripts")); err != nil {
			return err
		}
	}
	guidancePath := filepath.Join(targetRoot, "AGENTS.md")
	if exists(guidancePath) {
		guidancePath = filepath.Join(targetRoot, "AGENTS.gradient.md")
	}
	if tailorMode != "none" {
		if err := os.WriteFile(guidancePath, []byte(renderRepoGuidance(scan, level, profile)), 0o644); err != nil {
			return err
		}
		fmt.Println("create " + guidancePath)
		if err := completeAdoptedSkillBridges(targetRoot, scan); err != nil {
			return err
		}
		if err := writeRepoSkillAndAgent(targetRoot, scan); err != nil {
			return err
		}
	}
	if err := writeJSON(filepath.Join(targetRoot, ".gradient/init/repo-scan.json"), scan); err != nil {
		return err
	}
	if err := writeTargetRepoEvalPack(targetRoot, scan, level, profile); err != nil {
		return err
	}
	gy := filepath.Join(targetRoot, "gradient.yaml")
	if b, err := os.ReadFile(gy); err == nil {
		var data anymap
		if err := yaml.Unmarshal(b, &data); err == nil {
			name := slug(filepath.Base(targetRoot))
			data["name"] = name
			h := obj(data["harness"])
			h["profile"] = profile
			h["adoption_level"] = level
			h["tailor_mode"] = tailorMode
			h["repo_scan"] = ".gradient/init/repo-scan.json"
			applyScannedHarness(scan, h)
			h["local_skills"] = appendLocalSkillInventory(targetRoot, h)
			data["harness"] = h
			if err := writeYAML(gy, data); err != nil {
				return err
			}
		}
	}
	if err := appendGitignore(targetRoot); err != nil {
		return err
	}
	if initLevelAtLeast(level, "work") && len(glob(filepath.Join(targetRoot, "backlog.d/[0-9][0-9][0-9]-*.md"))) == 0 {
		fm := anymap{"id": "001-gradient-onboarding", "title": "Adopt Gradient for this workspace", "status": "ready", "lifecycle_stage": "Intent", "acceptance": []string{"gradient validate passes in this repo.", "gradient work list shows this item."}, "evidence_required": []string{"gradient validate", "gradient work list --status all"}}
		if err := writeDoc(filepath.Join(targetRoot, "backlog.d/001-gradient-onboarding.md"), fm, "## Notes\n\nInitial Gradient onboarding work item.\n"); err != nil {
			return err
		}
	}
	if initLevelAtLeast(level, "work") && (level != "harness" || os.Getenv("GRADIENT_INIT_ADOPT_BACKLOG") == "1") {
		if err := adoptBacklog(filepath.Join(targetRoot, "backlog.d")); err != nil {
			return err
		}
	}
	if initLevelAtLeast(level, "work") {
		if err := writeRepoImprovementItem(targetRoot, scan); err != nil {
			return err
		}
	}
	cwd, _ := os.Getwd()
	if err := os.Chdir(targetRoot); err != nil {
		return err
	}
	err = cmdResolve()
	if err == nil {
		err = cmdValidate()
	}
	if manifestErr := writeManagedManifest(root, targetRoot); err == nil {
		err = manifestErr
	}
	if chdirErr := os.Chdir(cwd); err == nil {
		err = chdirErr
	}
	return err
}

func writeTargetRepoEvalPack(targetRoot string, scan anymap, level, profile string) error {
	sourceAnchors := targetEvalSourceAnchors(scan)
	pack := anymap{
		"schema_version": 1,
		"generated_at":   now(),
		"scope":          "target-repo",
		"source_scan":    ".gradient/init/repo-scan.json",
		"source_anchors": sourceAnchors,
		"adoption_level": level,
		"profile":        profile,
		"promotion": anymap{
			"state":             "draft",
			"approval_required": true,
			"owner":             "repo maintainer",
			"note":              "Subagents may propose and test evals; Policy and reviewer approval promote them.",
		},
		"subagent_iteration": anymap{
			"intent":     "Design, implement, test, critique, and iterate repo-specific evals from target-repo evidence before promoting higher-autonomy agent work.",
			"dispatch":   "fleet-adapter",
			"max_rounds": 1,
			"lanes": []any{
				anymap{"id": "eval-designer", "module": "Policy", "responsibility": "Derive repo-specific eval cases from source evidence and acceptance risks."},
				anymap{"id": "eval-implementer", "module": "Harness", "responsibility": "Materialize deterministic checks or selected external runners without inventing product gates."},
				anymap{"id": "eval-tester", "module": "Policy", "responsibility": "Run target evals in disposable workspaces and record artifacts."},
				anymap{"id": "eval-critic", "module": "Policy", "responsibility": "Challenge false confidence, privacy leaks, overfit checks, and missing evidence."},
			},
		},
		"suites": []any{
			anymap{
				"id":           "repo-specific-harness",
				"module":       "Policy",
				"policy_stage": "Policy/Eval",
				"rationale":    "Initialized repositories need their own harness evals grounded in local evidence instead of inheriting Gradient-core quality gates.",
				"cases": []any{
					anymap{"id": "guidance-grounded-in-scan", "runner": "internal-target-repo-eval", "evaluator": "repo-scan-guidance-grounding", "subagent_lane": "eval-designer", "source_anchors": sourceAnchors, "failure_classes": []string{"generic scaffold", "missing repo evidence", "uncited harness claim"}, "summary": "Generated guidance reflects detected repo evidence instead of a generic scaffold."},
					anymap{"id": "product-gate-source", "runner": "internal-target-repo-eval", "evaluator": "repo-product-gate-source", "subagent_lane": "eval-implementer", "source_anchors": sourceAnchors, "failure_classes": []string{"guessed command", "missing product gate", "sparse evidence overclaim"}, "summary": "Product verification comes from executable scripts or explicit repo guidance, with sparse evidence handled conservatively."},
					anymap{"id": "gradient-product-gate-separation", "runner": "internal-target-repo-eval", "evaluator": "repo-gradient-product-gate-separation", "subagent_lane": "eval-tester", "source_anchors": []string{"docs/module-contracts.md#repo-gates-distinct"}, "failure_classes": []string{"gradient validate treated as product gate", "structural validation overclaimed"}, "summary": "Gradient structural validation remains distinct from the target product gate."},
					anymap{"id": "subagent-iteration-contract", "runner": "internal-target-repo-eval", "evaluator": "repo-subagent-iteration-contract", "subagent_lane": "eval-critic", "source_anchors": []string{"docs/architecture.md#fleet", "docs/module-contracts.md#policy-evals"}, "failure_classes": []string{"self-approval", "missing critique lane", "unbounded iteration"}, "summary": "The target eval pack declares design, implementation, test, and critique lanes for future Fleet dispatch."},
				},
			},
		},
	}
	return writeJSON(filepath.Join(targetRoot, ".gradient/evals/target-harness.json"), pack)
}

func targetEvalSourceAnchors(scan anymap) []string {
	var anchors []string
	for _, field := range []string{"docs", "package_manifests", "ci", "existing_harness_roots"} {
		anchors = append(anchors, stringSlice(scan[field])...)
	}
	if len(anchors) == 0 {
		anchors = append(anchors, ".gradient/init/repo-scan.json")
	}
	return dedupeSorted(anchors)
}

func validInitLevel(level string) bool {
	return in(level, "harness", "work", "assurance", "evidence", "policy", "context-fleet", "run-ledger", "org-control-plane")
}

func initLevelAtLeast(level, min string) bool {
	ranks := map[string]int{"harness": 1, "work": 2, "assurance": 3, "evidence": 3, "policy": 4, "context-fleet": 5, "run-ledger": 5, "org-control-plane": 6}
	return ranks[level] >= ranks[min]
}

func isDefaultHarnessPayload(path string) bool {
	return in(path, ".agents/skills", ".agents/agents", ".claude/agents", ".codex/agents", ".claude/skills", ".codex/skills", ".pi/skills", "harness")
}

func scanRepository(targetRoot string) anymap {
	scan := anymap{
		"schema_version":    1,
		"generated_at":      now(),
		"repo_name":         filepath.Base(targetRoot),
		"docs":              existingRelative(targetRoot, []string{"README.md", "README.adoc", "AGENTS.md", "CLAUDE.md", "docs"}),
		"package_manifests": detectedPackageManifests(targetRoot),
		"harness":           existingRelative(targetRoot, []string{".agent", ".agents", ".claude", ".codex", ".pi", "harness", "gradient.yaml"}),
		"ci":                existingRelative(targetRoot, []string{".github/workflows", ".gitlab-ci.yml", "Taskfile.yml", "Makefile"}),
	}
	scan["languages"] = detectedLanguages(targetRoot)
	scan["commands"] = detectedCommands(targetRoot)
	scan["product_gates"] = detectedProductGates(targetRoot)
	scan["existing_harness_roots"] = detectedHarnessRoots(targetRoot)
	scan["preferred_skill_root"] = preferredSkillRoot(targetRoot)
	scan["preferred_agent_root"] = preferredAgentRoot(targetRoot)
	scan["existing_skills"] = detectedSkillNames(targetRoot, asString(scan["preferred_skill_root"]))
	scan["skill_bridges"] = detectedSkillBridges(targetRoot)
	scan["agent_bridges"] = detectedAgentBridges(targetRoot)
	scan["guidance_extracts"] = extractGuidanceLines(targetRoot, []string{"stack", "gate", "invariant", "boundary", "test", "verify", "workflow", "architecture", "constraint"})
	scan["documented_invariants"] = extractGuidanceLines(targetRoot, []string{"invariant", "constraint", "rule", "must", "never", "required"})
	scan["module_boundaries"] = extractGuidanceLines(targetRoot, []string{"boundary", "boundaries", "architecture", "module", "ownership", "responsibility"})
	scan["test_idioms"] = extractGuidanceLines(targetRoot, []string{"test", "testing", "verify", "verification", "gate", "validate", "check", "workflow"})
	if shouldAdoptExistingHarness(scan) {
		scan["harness_strategy"] = "adopt-existing"
	} else {
		scan["harness_strategy"] = "gradient-native"
	}
	scan["readiness_hints"] = readinessHints(scan)
	return scan
}

func existingRelative(rootDir string, candidates []string) []string {
	var out []string
	for _, c := range candidates {
		if exists(filepath.Join(rootDir, c)) {
			out = append(out, c)
		}
	}
	return out
}

func detectedLanguages(targetRoot string) []string {
	var langs []string
	checks := map[string]string{"go.mod": "go", "package.json": "javascript", "pyproject.toml": "python", "Cargo.toml": "rust", "build.zig": "zig", "mix.exs": "elixir"}
	for file, lang := range checks {
		for _, manifest := range detectedPackageManifests(targetRoot) {
			if filepath.Base(manifest) == file {
				langs = appendUniqueString(langs, lang)
			}
		}
	}
	sort.Strings(langs)
	return langs
}

func detectedPackageManifests(targetRoot string) []string {
	names := map[string]bool{
		"go.mod": true, "package.json": true, "pyproject.toml": true, "Cargo.toml": true,
		"build.zig": true, "mix.exs": true, "mix.lock": true, "dagger.json": true,
		"bun.lock": true, "pnpm-lock.yaml": true, "yarn.lock": true, "package-lock.json": true,
	}
	return walkNames(targetRoot, names, 3)
}

func walkNames(targetRoot string, names map[string]bool, maxDepth int) []string {
	var out []string
	filepath.WalkDir(targetRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(targetRoot, path)
		if err != nil || rel == "." {
			return nil
		}
		parts := strings.Split(rel, string(os.PathSeparator))
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".git") || d.Name() == ".gradient" || d.Name() == "deps" || d.Name() == "_build" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			if len(parts) > maxDepth {
				return filepath.SkipDir
			}
			return nil
		}
		if len(parts) <= maxDepth+1 && names[d.Name()] {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func detectedCommands(targetRoot string) []string {
	var commands []string
	commands = append(commands, detectedProductGates(targetRoot)...)
	return dedupeSorted(commands)
}

func detectedProductGates(targetRoot string) []string {
	var gates []string
	gates = append(gates, detectedExecutableGateCommands(targetRoot)...)
	for _, line := range extractGuidanceLines(targetRoot, []string{"gate", "verify", "verification", "validate", "check", "test", "testing", "workflow"}) {
		for _, command := range commandCodeSpans(line) {
			gates = appendUniqueString(gates, command)
		}
	}
	return dedupeSorted(gates)
}

func detectedExecutableGateCommands(targetRoot string) []string {
	names := map[string]bool{
		"validate":    true,
		"validate.sh": true,
		"check":       true,
		"check.sh":    true,
		"test":        true,
		"test.sh":     true,
	}
	var commands []string
	for _, dir := range []string{"bin", "script", "scripts"} {
		entries, err := os.ReadDir(filepath.Join(targetRoot, dir))
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !names[entry.Name()] {
				continue
			}
			path := filepath.Join(targetRoot, dir, entry.Name())
			info, err := os.Stat(path)
			if err != nil || info.Mode()&0o111 == 0 {
				continue
			}
			commands = append(commands, "./"+filepath.ToSlash(filepath.Join(dir, entry.Name())))
		}
	}
	return commands
}

func commandCodeSpans(line string) []string {
	parts := strings.Split(line, "`")
	if len(parts) < 3 {
		return nil
	}
	var commands []string
	for i := 1; i < len(parts); i += 2 {
		candidate := strings.TrimSpace(parts[i])
		if looksLikeCommand(candidate) {
			commands = append(commands, candidate)
		}
	}
	return commands
}

func looksLikeCommand(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || strings.Contains(s, "\n") || strings.HasSuffix(s, ".") || strings.Contains(s, "://") {
		return false
	}
	if strings.HasPrefix(s, "./") || strings.HasPrefix(s, "/") {
		return true
	}
	fields := strings.Fields(s)
	if len(fields) < 2 {
		return false
	}
	first := strings.Trim(fields[0], "'\"")
	if in(strings.ToLower(first), "the", "a", "an", "this", "that", "if", "when", "use", "run") {
		return false
	}
	for _, r := range first {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '/' || r == '.' {
			continue
		}
		return false
	}
	return true
}

func extractGuidanceLines(targetRoot string, keywords []string) []string {
	var out []string
	for _, rel := range []string{"AGENTS.md", "CLAUDE.md", "README.md"} {
		b, err := os.ReadFile(filepath.Join(targetRoot, rel))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			clean := strings.TrimSpace(strings.TrimLeft(line, "#-*0123456789. "))
			if clean == "" || len(clean) > 220 {
				continue
			}
			lower := strings.ToLower(clean)
			for _, keyword := range keywords {
				if strings.Contains(lower, strings.ToLower(keyword)) {
					out = appendUniqueString(out, clean)
					break
				}
			}
			if len(out) >= 12 {
				return out
			}
		}
	}
	return out
}

func detectedHarnessRoots(targetRoot string) []string {
	return existingRelative(targetRoot, []string{".agent/skills", ".agents/skills", ".claude/skills", ".codex/skills", ".pi/skills", ".agent/agents", ".agents/agents", ".claude/agents", ".codex/agents"})
}

func preferredSkillRoot(targetRoot string) string {
	for _, p := range []string{".agent/skills", ".agents/skills"} {
		if exists(filepath.Join(targetRoot, p)) {
			return p
		}
	}
	return ".agents/skills"
}

func preferredAgentRoot(targetRoot string) string {
	for _, p := range []string{".agent/agents", ".agents/agents"} {
		if exists(filepath.Join(targetRoot, p)) {
			return p
		}
	}
	return ".agents/agents"
}

func detectedSkillBridges(targetRoot string) []string {
	return existingRelative(targetRoot, []string{".claude/skills", ".codex/skills", ".pi/skills"})
}

func detectedAgentBridges(targetRoot string) []string {
	return existingRelative(targetRoot, []string{".claude/agents", ".codex/agents"})
}

func detectedSkillNames(targetRoot, rootRel string) []string {
	var names []string
	for _, path := range glob(filepath.Join(targetRoot, rootRel, "*/SKILL.md")) {
		names = append(names, filepath.Base(filepath.Dir(path)))
	}
	sort.Strings(names)
	return names
}

func shouldAdoptExistingHarness(scan anymap) bool {
	return len(stringSlice(scan["existing_skills"])) > 0
}

func dedupeSorted(xs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range xs {
		x = strings.TrimSpace(x)
		if x != "" && !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	sort.Strings(out)
	return out
}

func applyScannedHarness(scan, h anymap) {
	h["skills"] = appendUniqueString(stringSlice(h["skills"]), "repo-workflow")
	h["agents"] = appendUniqueString(stringSlice(h["agents"]), "repo-guide")
	if asString(scan["harness_strategy"]) != "adopt-existing" {
		return
	}
	delete(h, "inventory_manifest")
	shared := defaultString(asString(scan["preferred_skill_root"]), ".agents/skills")
	agentRoot := defaultString(asString(scan["preferred_agent_root"]), ".agents/agents")
	skills := append([]string{}, stringSlice(scan["existing_skills"])...)
	skills = appendUniqueString(skills, "repo-workflow")
	h["shared_skill_root"] = shared
	lib := obj(h["primitive_library"])
	lib["name"] = "repo-local"
	lib["type"] = "repo-local"
	lib["path"] = shared
	lib["role"] = "adopted repository-local harness primitive library"
	h["primitive_library"] = lib
	h["skills"] = skills
	h["optional_skills"] = []string{}
	h["local_skills"] = []string{}
	h["agents"] = []string{"repo-guide"}
	h["agent_root"] = agentRoot
	h["bridges"] = stringSlice(scan["skill_bridges"])
	h["agent_bridges"] = stringSlice(scan["agent_bridges"])
}

func readinessHints(scan anymap) []string {
	var hints []string
	if len(stringSlice(scan["docs"])) == 0 {
		hints = append(hints, "Add README or agent-facing onboarding docs.")
	}
	if len(stringSlice(scan["ci"])) == 0 {
		hints = append(hints, "Add a committed CI or validation entrypoint.")
	}
	if len(stringSlice(scan["commands"])) == 0 {
		hints = append(hints, "Declare test, lint, or validation commands.")
	}
	if len(stringSlice(scan["harness"])) == 0 {
		hints = append(hints, "Commit a repo-local agent harness.")
	}
	return hints
}

func renderRepoGuidance(scan anymap, level, profile string) string {
	commands := stringSlice(scan["commands"])
	if len(commands) == 0 {
		commands = []string{"No product verification command detected. Add one as a readiness item before treating product changes as verified."}
	}
	return fmt.Sprintf(`# Gradient Repo Harness

This repository is Gradient-managed at adoption level '%s' with profile '%s'.

## Repo Signals

- Repository: '%s'
- Languages: %s
- Package manifests: %s
- Docs: %s
- CI/automation: %s
- Harness strategy: %s

## Agent Workflow

1. Read the repo docs listed above before changing product code.
2. Use the product verification commands below when they apply:

%s
3. Run 'gradient resolve' and 'gradient validate' to verify the Gradient harness
   projection. This is not a substitute for the product gate.

## Documented Invariants

%s

## Module Boundaries

%s

## Narrow Test Idioms

%s

## Gradient Contract

Gradient owns the repo-local harness projection and profile. Existing product
code is repo-owned; initialization logs improvement work instead of silently
editing product implementation.
`, level, profile, asString(scan["repo_name"]), joinOrDash(stringSlice(scan["languages"])), joinOrDash(stringSlice(scan["package_manifests"])), joinOrDash(stringSlice(scan["docs"])), joinOrDash(stringSlice(scan["ci"])), asString(scan["harness_strategy"]), markdownList(commands), markdownList(defaultList(stringSlice(scan["documented_invariants"]), "No invariants detected in existing guidance.")), markdownList(defaultList(stringSlice(scan["module_boundaries"]), "No module boundaries detected in existing guidance.")), markdownList(defaultList(stringSlice(scan["test_idioms"]), "No narrow test idioms detected in existing guidance.")))
}

func writeRepoSkillAndAgent(targetRoot string, scan anymap) error {
	shared := defaultString(asString(scan["preferred_skill_root"]), ".agents/skills")
	agentRoot := defaultString(asString(scan["preferred_agent_root"]), ".agents/agents")
	skillBridges := stringSlice(scan["skill_bridges"])
	agentBridges := stringSlice(scan["agent_bridges"])
	if asString(scan["harness_strategy"]) != "adopt-existing" {
		skillBridges = []string{".claude/skills", ".codex/skills", ".pi/skills"}
		agentBridges = []string{".claude/agents", ".codex/agents"}
	}
	skillDir := filepath.Join(targetRoot, shared, "repo-workflow")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(renderRepoWorkflowSkill(scan)), 0o644); err != nil {
		return err
	}
	for _, bridge := range skillBridges {
		target, _ := filepath.Rel(filepath.Join(targetRoot, bridge), filepath.Join(targetRoot, shared, "repo-workflow"))
		if err := linkOrMarker(filepath.Join(targetRoot, bridge, "repo-workflow"), filepath.ToSlash(target)); err != nil {
			return err
		}
	}

	agentPath := filepath.Join(targetRoot, agentRoot, "repo-guide.md")
	if err := os.MkdirAll(filepath.Dir(agentPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(agentPath, []byte(renderRepoGuideAgent(scan)), 0o644); err != nil {
		return err
	}
	for _, bridge := range agentBridges {
		target, _ := filepath.Rel(filepath.Join(targetRoot, bridge), filepath.Join(targetRoot, agentRoot, "repo-guide.md"))
		if strings.Contains(bridge, ".codex/agents") {
			if err := writeCodexAgentProjection(filepath.Join(targetRoot, bridge, "repo-guide.toml"), "repo-guide", "Repository-specific guide synthesized by Gradient init.", renderRepoGuideAgent(scan)); err != nil {
				return err
			}
			continue
		}
		if err := linkOrMarker(filepath.Join(targetRoot, bridge, "repo-guide.md"), filepath.ToSlash(target)); err != nil {
			return err
		}
	}
	return nil
}

func completeAdoptedSkillBridges(targetRoot string, scan anymap) error {
	if asString(scan["harness_strategy"]) != "adopt-existing" {
		return nil
	}
	shared := defaultString(asString(scan["preferred_skill_root"]), ".agents/skills")
	for _, bridge := range stringSlice(scan["skill_bridges"]) {
		for _, skill := range stringSlice(scan["existing_skills"]) {
			target, _ := filepath.Rel(filepath.Join(targetRoot, bridge), filepath.Join(targetRoot, shared, skill))
			if err := linkOrMarker(filepath.Join(targetRoot, bridge, skill), filepath.ToSlash(target)); err != nil {
				return err
			}
		}
	}
	return nil
}

func appendLocalSkillInventory(targetRoot string, h anymap) []string {
	known := map[string]bool{}
	for _, field := range []string{"skills", "optional_skills", "local_skills"} {
		for _, skill := range stringSlice(h[field]) {
			known[skill] = true
		}
	}
	if manifestPath := asString(h["inventory_manifest"]); manifestPath != "" {
		var manifest anymap
		if err := readJSON(filepath.Join(targetRoot, manifestPath), &manifest); err == nil {
			for _, field := range []string{"skills", "optional_skills", "local_skills"} {
				for _, skill := range stringSlice(manifest[field]) {
					known[skill] = true
				}
			}
		}
	}
	local := stringSlice(h["local_skills"])
	shared := defaultString(asString(h["shared_skill_root"]), ".agents/skills")
	for _, path := range glob(filepath.Join(targetRoot, shared, "*/SKILL.md")) {
		name := filepath.Base(filepath.Dir(path))
		if !known[name] {
			local = append(local, name)
			known[name] = true
		}
	}
	sort.Strings(local)
	return local
}

func writeCodexAgentProjection(path, name, description, instructions string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	content := fmt.Sprintf("name = %q\ndescription = %q\ndeveloper_instructions = %q\n", name, description, instructions)
	return os.WriteFile(path, []byte(content), 0o644)
}

func renderRepoWorkflowSkill(scan anymap) string {
	commands := stringSlice(scan["commands"])
	if len(commands) == 0 {
		commands = []string{"No product verification command detected. Add one before treating product changes as verified."}
	}
	return fmt.Sprintf(`---
name: repo-workflow
description: Use this repository's Gradient-detected workflow, docs, and verification commands.
user-invocable: true
---

# Repo Workflow

Repository: %s

## Read First

%s

## Verify With

%s

## Invariants

%s

## Module Boundaries

%s

## Test Idioms

%s

## Rules

- Prefer repository docs and detected commands over generic assumptions.
- Use product verification commands for product correctness.
- Run 'gradient resolve' and 'gradient validate' for the Gradient harness projection.
- Log product or readiness improvements as work items instead of silently changing product code during initialization.
`, asString(scan["repo_name"]), markdownList(defaultList(stringSlice(scan["docs"]), "README.md")), markdownList(commands), markdownList(defaultList(stringSlice(scan["documented_invariants"]), "No invariants detected in existing guidance.")), markdownList(defaultList(stringSlice(scan["module_boundaries"]), "No module boundaries detected in existing guidance.")), markdownList(defaultList(stringSlice(scan["test_idioms"]), "No narrow test idioms detected in existing guidance.")))
}

func renderRepoGuideAgent(scan anymap) string {
	return fmt.Sprintf(`# repo-guide

Use this agent when work requires repository-specific orientation before edits.

Focus:
- repo docs: %s
- languages: %s
- package manifests: %s
- CI/automation: %s
- harness strategy: %s
- product gates: %s

Before implementation, identify the relevant module boundaries, likely
verification commands, and any missing readiness evidence that should become
backlog work instead of silent product-code edits. Treat 'gradient validate' as
the harness gate, not the product correctness gate.
`, joinOrDash(stringSlice(scan["docs"])), joinOrDash(stringSlice(scan["languages"])), joinOrDash(stringSlice(scan["package_manifests"])), joinOrDash(stringSlice(scan["ci"])), asString(scan["harness_strategy"]), joinOrDash(stringSlice(scan["product_gates"])))
}

func defaultList(xs []string, fallback string) []string {
	if len(xs) > 0 {
		return xs
	}
	return []string{fallback}
}

func appendUniqueString(xs []string, value string) []string {
	for _, x := range xs {
		if x == value {
			return xs
		}
	}
	return append(xs, value)
}

func linkOrMarker(path, target string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if exists(path) {
		return nil
	}
	if err := os.Symlink(target, path); err == nil {
		return nil
	}
	return os.WriteFile(path, []byte("See "+target+"\n"), 0o644)
}

func joinOrDash(xs []string) string {
	if len(xs) == 0 {
		return "-"
	}
	return strings.Join(xs, ", ")
}

func markdownList(xs []string) string {
	var b strings.Builder
	for _, x := range xs {
		b.WriteString("- `")
		b.WriteString(x)
		b.WriteString("`\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func writeRepoImprovementItem(targetRoot string, scan anymap) error {
	hints := stringSlice(scan["readiness_hints"])
	if len(hints) == 0 {
		return nil
	}
	path := filepath.Join(targetRoot, "backlog.d/002-improve-agent-readiness.md")
	if exists(path) {
		return nil
	}
	fm := anymap{
		"id":              "002-improve-agent-readiness",
		"title":           "Improve agent readiness from Gradient init scan",
		"status":          "ready",
		"lifecycle_stage": "Policy/Eval",
		"acceptance":      []string{"The repository has explicit docs, verification commands, harness guidance, and automation appropriate for agent work."},
		"evidence_required": []string{
			"gradient readiness",
			"gradient validate",
		},
	}
	body := "## Init Scan Findings\n\n" + markdownList(hints) + "\n"
	return writeDoc(path, fm, body)
}
