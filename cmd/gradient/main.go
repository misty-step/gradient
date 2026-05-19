package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type anymap map[string]any

var root string

func main() {
	var err error
	root, err = repoRoot()
	if err != nil {
		die(err)
	}
	if err := os.Chdir(root); err != nil {
		die(err)
	}
	args := os.Args[1:]
	cmd := "help"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	switch cmd {
	case "validate":
		err = cmdValidate()
	case "resolve":
		err = cmdResolve()
	case "eval":
		err = cmdEval(args)
	case "readiness":
		err = cmdReadiness(args)
	case "work":
		err = cmdWork(args)
	case "feedback":
		err = cmdFeedback(args)
	case "context":
		err = cmdContext(args)
	case "fleet":
		err = cmdFleet(args)
	case "trace":
		err = cmdTrace(args)
	case "capture":
		err = cmdCapture(args)
	case "close":
		err = cmdClose(args)
	case "report":
		err = cmdReport(args)
	case "status":
		err = cmdStatus(args)
	case "init":
		err = cmdInit(args)
	case "upgrade":
		err = cmdUpgrade(args)
	case "install-global":
		err = cmdInstallGlobal()
	case "config":
		err = cmdConfig()
	case "help", "-h", "--help":
		help()
	default:
		err = fmt.Errorf("unknown command: %s", cmd)
	}
	if err != nil {
		die(err)
	}
}

func die(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func repoRoot() (string, error) {
	if out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output(); err == nil {
		return strings.TrimSpace(string(out)), nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return wd, nil
}

func help() {
	fmt.Print(`usage: gradient <command> [args]

commands:
  validate                    validate Gradient profiles, harness, work, and artifacts
  resolve                     derive .gradient/harness/resolution.json from gradient.yaml
  capture <backlog-item.md>    capture evidence for a backlog.d work item
  eval [--report path|--no-report]
                              run Gradient structural evals and quality gates
  eval list                   list durable eval reports
  eval show [latest|path]      inspect a durable eval report
  readiness [--route backlog] generate a repo readiness report and optional backlog remediation items
  close <backlog-item.md>      close work only after evidence and policy pass
  report [--latest|evidence]   print a human-readable Gradient evidence report
  work <subcommand>            list, show, claim, and transition backlog.d work
  feedback <subcommand>        report, inspect, and route operator feedback
  context <subcommand>         generate repo or synthetic private context bundles
  fleet <subcommand>           start, inspect, complete, or abort local supervised runs
  trace <subcommand>           inspect local trace backends or attach trace refs to evidence
  status [--check]             report global install and harness discovery state
  init system                 install or refresh the machine-level Gradient hook
  init repo [--profile name] [--level harness|work|evidence] [repo]
                              seed a git repo with a tailored Gradient harness
  init [--profile name] <repo> legacy alias for init repo --level evidence
  upgrade [--dry-run|--apply] <repo>
                              update managed Gradient assets in an initialized repo
  install-global               install the gradient command and user config
  config                       print ~/.gradient/config.yaml
`)
}

func readJSON(path string, out any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func writeYAML(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func readYAML(path string, out any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(b, out)
}

func now() string {
	return time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)
}

func stamp() string {
	return strings.ToLower(time.Now().UTC().Format("20060102T150405Z"))
}

func slug(s string) string {
	re := regexp.MustCompile(`[^a-z0-9-]+`)
	out := strings.Trim(re.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if out == "" {
		return "item"
	}
	if len(out) > 80 {
		return strings.Trim(out[:80], "-")
	}
	return out
}

func rel(path string) string {
	if r, err := filepath.Rel(root, path); err == nil {
		return r
	}
	return path
}

func splitDoc(path string) (anymap, string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	text := string(b)
	if !strings.HasPrefix(text, "---\n") {
		return nil, "", fmt.Errorf("%s missing YAML frontmatter", path)
	}
	rest := strings.TrimPrefix(text, "---\n")
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return nil, "", fmt.Errorf("%s missing YAML frontmatter terminator", path)
	}
	fmText := rest[:idx]
	body := strings.TrimLeft(rest[idx+4:], "\n")
	var fm anymap
	if err := yaml.Unmarshal([]byte(fmText), &fm); err != nil {
		return nil, "", err
	}
	return fm, body, nil
}

func writeDoc(path string, fm anymap, body string) error {
	b, err := yaml.Marshal(fm)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte("---\n"+string(b)+"---\n\n"+body), 0o644)
}

func asString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	default:
		return ""
	}
}

func asInt(v any) (int, bool) {
	switch x := v.(type) {
	case int:
		return x, true
	case int64:
		return int(x), true
	case float64:
		return int(x), true
	default:
		return 0, false
	}
}

func stringSlice(v any) []string {
	var out []string
	switch x := v.(type) {
	case []any:
		for _, item := range x {
			if s := asString(item); s != "" {
				out = append(out, s)
			}
		}
	case []string:
		return x
	}
	return out
}

func anySlice(v any) []any {
	if xs, ok := v.([]any); ok {
		return xs
	}
	return nil
}

func obj(v any) anymap {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	if m, ok := v.(anymap); ok {
		return m
	}
	return anymap{}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func mustDir(path string) error {
	return os.MkdirAll(path, 0o755)
}

func glob(pattern string) []string {
	matches, _ := filepath.Glob(pattern)
	sort.Strings(matches)
	return matches
}

func loadProfile(path string) (anymap, error) {
	var data anymap
	if err := readYAML(path, &data); err != nil {
		return nil, err
	}
	if parent := asString(data["extends"]); parent != "" {
		base, err := loadProfile(filepath.Join("profiles", parent+".yaml"))
		if err != nil {
			return nil, err
		}
		data = deepMerge(base, data)
		data["extends"] = parent
	}
	return data, nil
}

func deepMerge(base, overlay anymap) anymap {
	out := anymap{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		if k == "extends" {
			continue
		}
		if bv, ok := out[k].(map[string]any); ok {
			if ov, ok := v.(map[string]any); ok {
				out[k] = deepMerge(bv, ov)
				continue
			}
		}
		out[k] = v
	}
	return out
}

func cmdResolve() error {
	profile, err := loadProfile("gradient.yaml")
	if err != nil {
		return err
	}
	h := obj(profile["harness"])
	shared := asString(h["shared_skill_root"])
	if shared == "" {
		shared = asString(obj(h["primitive_library"])["path"])
	}
	if shared == "" {
		shared = ".agents/skills"
	}
	if err := applyHarnessManifest(h); err != nil {
		return err
	}
	agentRoot := asString(h["agent_root"])
	if agentRoot == "" {
		agentRoot = ".agents/agents"
	}
	res := anymap{
		"$schema":           "../../schemas/harness-resolution.schema.json",
		"id":                fmt.Sprintf("%s-%s", slug(asString(profile["name"])), slug(asString(h["profile"]))),
		"profile":           asString(h["profile"]),
		"implementation":    asString(h["implementation"]),
		"primitive_library": h["primitive_library"],
		"shared_skill_root": shared,
		"bridges":           stringSlice(h["bridges"]),
		"skills":            stringSlice(h["skills"]),
		"optional_skills":   stringSlice(h["optional_skills"]),
		"local_skills":      stringSlice(h["local_skills"]),
		"agents":            stringSlice(h["agents"]),
		"agent_root":        agentRoot,
		"agent_bridges":     stringSlice(h["agent_bridges"]),
		"providers":         stringSlice(h["providers"]),
		"default_budget":    asString(h["default_budget"]),
		"adoption_level":    asString(h["adoption_level"]),
		"repo_scan":         asString(h["repo_scan"]),
	}
	if err := writeJSON(".gradient/harness/resolution.json", res); err != nil {
		return err
	}
	fmt.Println(".gradient/harness/resolution.json")
	return nil
}

func applyHarnessManifest(h anymap) error {
	manifestPath := asString(h["inventory_manifest"])
	if manifestPath == "" {
		return nil
	}
	var manifest anymap
	if err := readJSON(manifestPath, &manifest); err != nil {
		return fmt.Errorf("read harness inventory manifest %s: %w", manifestPath, err)
	}
	for _, key := range []string{"bridges", "skills", "optional_skills", "local_skills", "agents", "agent_bridges"} {
		if value, ok := manifest[key]; ok {
			h[key] = mergeStringLists(stringSlice(value), stringSlice(h[key]))
		}
	}
	for _, key := range []string{"agent_root"} {
		if asString(h[key]) == "" {
			if value, ok := manifest[key]; ok {
				h[key] = value
			}
		}
	}
	if _, ok := h["primitive_library"]; !ok {
		if value, ok := manifest["primitive_library"]; ok {
			h["primitive_library"] = value
		}
	}
	return nil
}

func mergeStringLists(base, overlay []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, list := range [][]string{base, overlay} {
		for _, value := range list {
			if value == "" || seen[value] {
				continue
			}
			out = append(out, value)
			seen[value] = true
		}
	}
	return out
}

func cmdValidate() error {
	if err := validateSchemas(); err != nil {
		return err
	}
	if err := validateProfiles(); err != nil {
		return err
	}
	if shouldValidateWorkArtifacts() {
		if err := validateWork(); err != nil {
			return err
		}
	} else {
		fmt.Println("skip work validation for harness-only adoption")
	}
	if err := validateJSONArtifacts(); err != nil {
		return err
	}
	if err := validateHarness(); err != nil {
		return err
	}
	if err := validatePublicSafe(); err != nil {
		return err
	}
	fmt.Println("gradient validation passed")
	return nil
}

func shouldValidateWorkArtifacts() bool {
	profile, err := loadProfile("gradient.yaml")
	if err != nil {
		return true
	}
	level := asString(obj(profile["harness"])["adoption_level"])
	return level == "" || initLevelAtLeast(level, "work")
}

func validateSchemas() error {
	for _, path := range glob("schemas/*.json") {
		var v any
		if err := readJSON(path, &v); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		fmt.Printf("ok schema %s\n", path)
	}
	return nil
}

func validateProfiles() error {
	for _, path := range append(glob("profiles/*.yaml"), "gradient.yaml.example", "gradient.yaml") {
		if !exists(path) {
			continue
		}
		p, err := loadProfile(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		for _, key := range []string{"name", "version", "harness", "work", "fleet", "policy", "context"} {
			if _, ok := p[key]; !ok {
				return fmt.Errorf("%s missing required profile key %s", path, key)
			}
		}
		lib := obj(obj(p["harness"])["primitive_library"])
		if asString(lib["type"]) == "local-path" && path == "gradient.yaml" {
			lp := asString(lib["path"])
			if lp == "" || !exists(filepath.Clean(os.ExpandEnv(lp))) {
				return fmt.Errorf("%s local harness library missing: %s", path, lp)
			}
		}
		if err := validateSupplyChainReleaseDelayProfile(path, p); err != nil {
			return err
		}
		fmt.Printf("ok profile %s\n", path)
	}
	for _, path := range glob("standards/*.yaml") {
		var v anymap
		if err := readYAML(path, &v); err != nil {
			return err
		}
		if _, ok := v["policy_packs"]; !ok {
			return fmt.Errorf("%s missing policy_packs", path)
		}
		if err := validateSupplyChainReleaseDelayStandard(path, v); err != nil {
			return err
		}
		fmt.Printf("ok standards-manifest %s\n", path)
	}
	return nil
}

func validateSupplyChainReleaseDelayProfile(path string, profile anymap) error {
	standards := obj(profile["standards"])
	policyPacks := stringSlice(standards["policy_packs"])
	if !containsString(policyPacks, "security-defaults") {
		return nil
	}
	supplyChain := obj(obj(profile["policy"])["supply_chain"])
	if len(supplyChain) == 0 {
		return fmt.Errorf("%s security-defaults policy pack requires policy.supply_chain", path)
	}
	for _, key := range []string{"package_manager", "lockfile", "frozen_installs", "lifecycle_scripts"} {
		if asString(supplyChain[key]) == "" {
			return fmt.Errorf("%s security-defaults policy pack requires policy.supply_chain.%s", path, key)
		}
	}
	age, ok := asInt(supplyChain["minimum_release_age_seconds"])
	if !ok || age <= 0 {
		return fmt.Errorf("%s security-defaults policy pack requires positive policy.supply_chain.minimum_release_age_seconds", path)
	}
	if _, ok := supplyChain["release_age_exceptions"]; !ok {
		return fmt.Errorf("%s security-defaults policy pack requires policy.supply_chain.release_age_exceptions", path)
	}
	return nil
}

func validateSupplyChainReleaseDelayStandard(path string, manifest anymap) error {
	if !containsString(stringSlice(manifest["policy_packs"]), "security-defaults") {
		return nil
	}
	releaseDelay := obj(obj(manifest["supply_chain"])["release_delay"])
	if len(releaseDelay) == 0 {
		return fmt.Errorf("%s security-defaults policy pack requires supply_chain.release_delay", path)
	}
	age, ok := asInt(releaseDelay["minimum_age_seconds"])
	if !ok || age <= 0 {
		return fmt.Errorf("%s supply_chain.release_delay.minimum_age_seconds must be positive", path)
	}
	for _, requiredScope := range []string{"direct_dependencies", "transitive_dependencies", "new_resolutions"} {
		if !containsString(stringSlice(releaseDelay["scope"]), requiredScope) {
			return fmt.Errorf("%s supply_chain.release_delay.scope missing %s", path, requiredScope)
		}
	}
	if !in(asString(releaseDelay["enforcement"]), "adapter_required", "deployment_defined") {
		return fmt.Errorf("%s supply_chain.release_delay.enforcement must be adapter_required or deployment_defined", path)
	}
	exceptionPolicy := obj(releaseDelay["exception_policy"])
	for _, key := range []string{"adapter", "required_fields", "expiry_required", "approval_required"} {
		if _, ok := exceptionPolicy[key]; !ok {
			return fmt.Errorf("%s supply_chain.release_delay.exception_policy missing %s", path, key)
		}
	}
	for _, field := range []string{"owner", "reason", "expires_at", "approver", "risk"} {
		if !containsString(stringSlice(exceptionPolicy["required_fields"]), field) {
			return fmt.Errorf("%s supply_chain.release_delay.exception_policy.required_fields missing %s", path, field)
		}
	}
	if len(stringSlice(releaseDelay["evidence_required"])) == 0 {
		return fmt.Errorf("%s supply_chain.release_delay.evidence_required must not be empty", path)
	}
	return nil
}

func workPaths(includeDone bool) []string {
	paths := glob("backlog.d/[0-9][0-9][0-9]-*.md")
	if includeDone {
		paths = append(paths, glob("backlog.d/_done/[0-9][0-9][0-9]-*.md")...)
	}
	sort.Strings(paths)
	return paths
}

func validateWork() error {
	seen := map[string]bool{}
	for _, path := range workPaths(true) {
		fm, _, err := splitDoc(path)
		if err != nil {
			return err
		}
		id := asString(fm["id"])
		if id == "" || seen[id] {
			return fmt.Errorf("%s invalid or duplicate work id %q", path, id)
		}
		seen[id] = true
		status := asString(fm["status"])
		if !in(status, "ready", "leased", "blocked", "done", "failed") {
			return fmt.Errorf("%s invalid status %q", path, status)
		}
		if len(stringSlice(fm["acceptance"])) == 0 || len(stringSlice(fm["evidence_required"])) == 0 {
			return fmt.Errorf("%s missing acceptance or evidence_required", path)
		}
		if module := asString(fm["module"]); module != "" && !in(module, "Harness", "Work", "Fleet", "Policy", "Context") {
			return fmt.Errorf("%s invalid module %q", path, module)
		}
		fmt.Printf("ok work %s\n", path)
	}
	return nil
}

func validateJSONArtifacts() error {
	profile, _ := loadProfile("gradient.yaml")
	contextPolicy := contextPolicyFromProfile(profile)
	checks := map[string]string{
		".gradient/context/*.json":       "context",
		".gradient/evidence/*.json":      "evidence",
		".gradient/policy/*.json":        "policy",
		".gradient/feedback/*.json":      "feedback",
		".gradient/runs/*/run.json":      "fleet-run",
		".gradient/harness/*.json":       "harness",
		".gradient/readiness/*.json":     "readiness",
		".gradient/evals/reports/*.json": "eval-report",
		"evals/*.json":                   "eval",
	}
	for pattern, label := range checks {
		for _, path := range glob(pattern) {
			var v any
			if err := readJSON(path, &v); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			if label == "context" {
				if err := validateContextBundle(path, obj(v), contextPolicy); err != nil {
					return err
				}
			}
			if label == "fleet-run" {
				if err := validateFleetRun(path, obj(v)); err != nil {
					return err
				}
			}
			fmt.Printf("ok %s %s\n", label, path)
		}
	}
	return nil
}

type contextPolicy struct {
	allowedLabels map[string]bool
	sources       map[string]anymap
}

func contextPolicyFromProfile(profile anymap) contextPolicy {
	policy := contextPolicy{allowedLabels: map[string]bool{}, sources: map[string]anymap{}}
	context := obj(profile["context"])
	for _, label := range stringSlice(context["allowed_permission_labels"]) {
		policy.allowedLabels[label] = true
	}
	if label := asString(context["permissions"]); label != "" && !strings.Contains(label, "_") {
		policy.allowedLabels[label] = true
	}
	if rawSources, ok := context["sources"].([]any); ok {
		for _, raw := range rawSources {
			source := obj(raw)
			id := asString(source["id"])
			if id == "" {
				continue
			}
			policy.sources[id] = source
			if label := asString(source["permission_label"]); label != "" {
				policy.allowedLabels[label] = true
			}
		}
	}
	return policy
}

func validateContextBundle(path string, bundle anymap, policy contextPolicy) error {
	for _, key := range []string{"schema_version", "id", "scope", "mode", "query"} {
		if _, ok := bundle[key]; !ok {
			return fmt.Errorf("%s missing context field %s", path, key)
		}
	}
	if !in(asString(bundle["mode"]), "assist", "authoritative", "forensics", "chat") {
		return fmt.Errorf("%s invalid context mode %q", path, asString(bundle["mode"]))
	}
	items, ok := bundle["items"].([]any)
	if !ok || len(items) == 0 {
		return fmt.Errorf("%s missing context items", path)
	}
	for i, raw := range items {
		item := obj(raw)
		prefix := fmt.Sprintf("%s item %d", path, i)
		for _, key := range []string{"id", "type", "body", "source", "provenance", "freshness", "permission_labels", "redaction_status", "citations"} {
			if _, ok := item[key]; !ok {
				return fmt.Errorf("%s missing %s", prefix, key)
			}
		}
		if !in(asString(item["type"]), "fact", "decision", "requirement", "procedure", "evidence", "conversation_snippet") {
			return fmt.Errorf("%s invalid type %q", prefix, asString(item["type"]))
		}
		source := obj(item["source"])
		for _, key := range []string{"adapter", "kind", "uri"} {
			if asString(source[key]) == "" {
				return fmt.Errorf("%s missing source.%s", prefix, key)
			}
		}
		if !in(asString(source["kind"]), "repo_doc", "work_item", "local_note", "support_doc", "chat", "email", "issue_tracker", "evidence_history", "external_system", "synthetic_private_source") {
			return fmt.Errorf("%s invalid source.kind %q", prefix, asString(source["kind"]))
		}
		if configured, ok := policy.sources[asString(source["adapter"])]; ok {
			if kind := asString(configured["kind"]); kind != "" && kind != asString(source["kind"]) {
				return fmt.Errorf("%s source kind %q does not match configured source %q", prefix, asString(source["kind"]), asString(source["adapter"]))
			}
		} else if len(policy.sources) > 0 {
			return fmt.Errorf("%s source adapter %q is not configured", prefix, asString(source["adapter"]))
		}
		provenance := obj(item["provenance"])
		for _, key := range []string{"collected_at", "collected_by"} {
			if asString(provenance[key]) == "" {
				return fmt.Errorf("%s missing provenance.%s", prefix, key)
			}
		}
		freshness := obj(item["freshness"])
		if !in(asString(freshness["status"]), "current", "stale", "unknown", "policy_blocked") || asString(freshness["checked_at"]) == "" {
			return fmt.Errorf("%s invalid freshness", prefix)
		}
		if len(stringSlice(item["permission_labels"])) == 0 {
			return fmt.Errorf("%s missing permission labels", prefix)
		}
		for _, label := range stringSlice(item["permission_labels"]) {
			if len(policy.allowedLabels) > 0 && !policy.allowedLabels[label] {
				return fmt.Errorf("%s permission label %q is not allowed by profile", prefix, label)
			}
			if configured, ok := policy.sources[asString(source["adapter"])]; ok {
				if sourceLabel := asString(configured["permission_label"]); sourceLabel != "" && sourceLabel != label {
					return fmt.Errorf("%s permission label %q does not match configured source %q", prefix, label, asString(source["adapter"]))
				}
			}
		}
		if !in(asString(item["redaction_status"]), "none", "redacted", "blocked") {
			return fmt.Errorf("%s invalid redaction_status", prefix)
		}
		citations, ok := item["citations"].([]any)
		if !ok || len(citations) == 0 {
			return fmt.Errorf("%s missing citations", prefix)
		}
		for j, rawCitation := range citations {
			citation := obj(rawCitation)
			if asString(citation["label"]) == "" || asString(citation["uri"]) == "" {
				return fmt.Errorf("%s citation %d missing label or uri", prefix, j)
			}
			if err := validateCitationURI(prefix, asString(citation["uri"])); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateCitationURI(prefix, uri string) error {
	if strings.Contains(uri, "://") {
		return nil
	}
	path := uri
	if before, _, ok := strings.Cut(path, "#"); ok {
		path = before
	}
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("%s citation has empty local path", prefix)
	}
	if filepath.IsAbs(path) {
		return fmt.Errorf("%s citation must not use absolute local path %q", prefix, uri)
	}
	if !exists(path) {
		return fmt.Errorf("%s citation path does not exist: %s", prefix, uri)
	}
	return nil
}

func validateFleetRun(path string, run anymap) error {
	for _, key := range []string{"id", "layer", "backend", "status", "work_item_ids", "harness_id", "started_at", "events", "artifacts"} {
		if _, ok := run[key]; !ok {
			return fmt.Errorf("%s missing fleet run field %s", path, key)
		}
	}
	layer := asString(run["layer"])
	if !in(layer, "run-ledger", "orchestration") {
		return fmt.Errorf("%s invalid fleet layer %q", path, layer)
	}
	if layer == "run-ledger" {
		if _, ok := run["orchestration"]; ok {
			return fmt.Errorf("%s run-ledger must not include orchestration metadata", path)
		}
	}
	if layer == "orchestration" && asString(obj(run["orchestration"])["adapter"]) == "" {
		return fmt.Errorf("%s orchestration run missing adapter", path)
	}
	if !in(asString(run["status"]), "running", "waiting", "succeeded", "failed", "aborted") {
		return fmt.Errorf("%s invalid fleet status %q", path, asString(run["status"]))
	}
	events, ok := run["events"].([]any)
	if !ok || len(events) == 0 {
		return fmt.Errorf("%s missing fleet events", path)
	}
	for i, raw := range events {
		event := obj(raw)
		typ := asString(event["type"])
		if !in(typ, "start", "approval", "dispatch", "retry", "intervention", "artifact", "validation", "handoff", "status", "complete", "abort", "dead_letter") {
			return fmt.Errorf("%s event %d invalid type %q", path, i, typ)
		}
		if layer == "run-ledger" && in(typ, "dispatch", "retry", "dead_letter") {
			return fmt.Errorf("%s run-ledger event %d uses orchestration type %q", path, i, typ)
		}
		if asString(event["at"]) == "" || asString(event["summary"]) == "" {
			return fmt.Errorf("%s event %d missing timestamp or summary", path, i)
		}
	}
	if ctx := asString(run["context_bundle_id"]); strings.HasPrefix(ctx, "pending") {
		return fmt.Errorf("%s must not use placeholder context bundle id %q", path, ctx)
	}
	return nil
}

func validateHarness() error {
	var res anymap
	if err := readJSON(".gradient/harness/resolution.json", &res); err != nil {
		return err
	}
	if err := validateSkillInventory(res); err != nil {
		return err
	}
	if err := validateAgentInventory(res); err != nil {
		return err
	}
	fmt.Println("ok harness resolution")
	return nil
}

func validateSkillInventory(res anymap) error {
	shared := asString(res["shared_skill_root"])
	for _, skill := range stringSlice(res["skills"]) {
		if !exists(filepath.Join(shared, skill, "SKILL.md")) {
			return fmt.Errorf("resolved skill missing SKILL.md: %s", skill)
		}
		for _, bridge := range stringSlice(res["bridges"]) {
			if !exists(filepath.Join(bridge, skill)) {
				return fmt.Errorf("skill bridge missing: %s/%s", bridge, skill)
			}
		}
	}
	sourceSkills := map[string]bool{}
	bridgeSkills := map[string]bool{}
	for _, skill := range stringSlice(res["skills"]) {
		sourceSkills[skill] = true
		bridgeSkills[skill] = true
	}
	for _, skill := range stringSlice(res["optional_skills"]) {
		sourceSkills[skill] = true
		bridgeSkills[skill] = true
		if !exists(filepath.Join(shared, skill, "SKILL.md")) {
			return fmt.Errorf("optional skill missing SKILL.md: %s", skill)
		}
	}
	for _, skill := range stringSlice(res["local_skills"]) {
		sourceSkills[skill] = true
		if !exists(filepath.Join(shared, skill, "SKILL.md")) {
			return fmt.Errorf("local skill missing SKILL.md: %s", skill)
		}
	}
	sharedEntries, err := os.ReadDir(shared)
	if err != nil {
		return err
	}
	for _, entry := range sharedEntries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if exists(filepath.Join(shared, entry.Name(), "SKILL.md")) && !sourceSkills[entry.Name()] {
			return fmt.Errorf("shared skill root has unmanaged entry %s/%s", shared, entry.Name())
		}
	}
	for _, bridge := range stringSlice(res["bridges"]) {
		entries, err := os.ReadDir(bridge)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			if !bridgeSkills[name] {
				return fmt.Errorf("skill bridge has unmanaged entry %s/%s", bridge, name)
			}
		}
	}
	return nil
}

func validateAgentInventory(res anymap) error {
	agentRoot := asString(res["agent_root"])
	if agentRoot == "" {
		agentRoot = ".agents/agents"
	}
	for _, agent := range stringSlice(res["agents"]) {
		name := agent + ".md"
		if !exists(filepath.Join(agentRoot, name)) {
			return fmt.Errorf("resolved agent missing native definition: %s", name)
		}
		for _, bridge := range stringSlice(res["agent_bridges"]) {
			if !exists(filepath.Join(bridge, name)) && !exists(filepath.Join(bridge, agent+".toml")) {
				return fmt.Errorf("agent bridge missing: %s/%s", bridge, name)
			}
		}
	}
	allowedAgents := map[string]bool{}
	for _, agent := range stringSlice(res["agents"]) {
		allowedAgents[agent+".md"] = true
		allowedAgents[agent+".toml"] = true
	}
	for _, bridge := range stringSlice(res["agent_bridges"]) {
		entries, err := os.ReadDir(bridge)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".spellbook") {
				continue
			}
			if !allowedAgents[name] {
				return fmt.Errorf("agent bridge has unmanaged entry %s/%s", bridge, name)
			}
		}
	}
	return nil
}

func validatePublicSafe() error {
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`sk-[A-Za-z0-9_-]{20,}`),
		regexp.MustCompile(`sk-proj-[A-Za-z0-9_-]{20,}`),
		regexp.MustCompile(`ghp_[A-Za-z0-9_]{20,}`),
		regexp.MustCompile(`github_pat_[A-Za-z0-9_]{20,}`),
		regexp.MustCompile(`BEGIN (RSA |OPENSSH )?PRIVATE KEY`),
		regexp.MustCompile(`(?i)aws_secret_access_key\s*=`),
	}
	for _, dir := range []string{"backlog.d", ".gradient", ".agents", ".claude", ".codex", ".pi", "harness", "examples", "schemas", "docs", "profiles", ".github"} {
		filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || strings.Contains(path, ".gradient/private") {
				return nil
			}
			b, _ := os.ReadFile(path)
			for _, p := range patterns {
				if p.Match(b) {
					err = fmt.Errorf("public-safe fixture matched %s: %s", p.String(), path)
					return err
				}
			}
			return nil
		})
	}
	fmt.Println("ok public-safe scan")
	return nil
}

func cmdEval(args []string) error {
	if len(args) > 0 && args[0] == "list" {
		return cmdEvalList(args[1:])
	}
	if len(args) > 0 && args[0] == "show" {
		return cmdEvalShow(args[1:])
	}
	reportPath := ""
	noReport := false
	var results []evalResult
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--report" && i+1 < len(args):
			reportPath, i = args[i+1], i+1
		case args[i] == "--no-report":
			noReport = true
		default:
			return errors.New("usage: gradient eval [--report <path>|--no-report]")
		}
	}
	if err := validatePublicSafe(); err != nil {
		return err
	}
	results = append(results, passEval("public-safe-scan", "structural", "Policy", "Policy/Eval", "current-repo", "internal-public-safe", "Repository artifacts do not contain blocked private or secret patterns.", time.Time{}))
	for _, path := range []string{"evals/security-fixtures.json", "evals/trace-fixtures.json", "evals/readiness-fixtures.json", "evals/gradient-quality-fixtures.json"} {
		start := time.Now()
		var v any
		if err := readJSON(path, &v); err != nil {
			return err
		}
		result := passEval(slug(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))), "fixture-shape", "Policy", "Policy/Eval", "current-repo", "json-parse", path+" is valid JSON.", start)
		result.Evaluator = "readJSON"
		result.ArtifactRef = path
		results = append(results, result)
	}
	fmt.Println("PASS eval fixture JSON")
	start := time.Now()
	if err := evaluateReadinessFixtures("evals/readiness-fixtures.json"); err != nil {
		return err
	}
	result := passEval("readiness-low-high-fixtures", "readiness", "Policy", "Policy/Eval", "current-repo", "internal-readiness-fixtures", "Readiness fixture calibration separates low-readiness from high-readiness synthetic repositories.", start)
	result.Evaluator = "evaluateReadinessFixtures"
	result.ArtifactRef = "evals/readiness-fixtures.json"
	results = append(results, result)
	fmt.Println("PASS readiness low/high fixtures")
	start = time.Now()
	if len(glob(".gradient/evidence/*.json")) == 0 {
		return errors.New("no evidence packets found")
	}
	for _, path := range glob(".gradient/evidence/*.json") {
		var ev anymap
		if err := readJSON(path, &ev); err != nil {
			return err
		}
		kinds := map[string]bool{}
		for _, a := range ev["artifacts"].([]any) {
			kinds[asString(obj(a)["kind"])] = true
		}
		for _, k := range []string{"work-item", "fleet-run", "context-bundle", "policy-outcome"} {
			if !kinds[k] {
				return fmt.Errorf("%s missing artifact kind %s", path, k)
			}
		}
	}
	result = passEval("evidence-packet-artifact-kinds", "evidence", "Policy", "Evidence", "current-repo", "internal-evidence-completeness", "Every evidence packet includes work-item, fleet-run, context-bundle, and policy-outcome artifact links.", start)
	result.Evaluator = "cmdEval"
	results = append(results, result)
	fmt.Println("PASS evidence completeness")
	start = time.Now()
	profile, _ := loadProfile("gradient.yaml")
	contextPolicy := contextPolicyFromProfile(profile)
	for _, path := range glob(".gradient/context/*.json") {
		var bundle anymap
		if err := readJSON(path, &bundle); err != nil {
			return err
		}
		if err := validateContextBundle(path, bundle, contextPolicy); err != nil {
			return err
		}
	}
	result = passEval("context-bundle-provenance", "context", "Context", "Evidence", "current-repo", "internal-context-validation", "Context bundles satisfy provenance, freshness, permissions, citations, and redaction policy.", start)
	result.Evaluator = "validateContextBundle"
	results = append(results, result)
	fmt.Println("PASS context bundle validation")
	start = time.Now()
	if err := validateHarness(); err != nil {
		return err
	}
	result = passEval("harness-default-contract", "harness", "Harness", "Policy/Eval", "current-repo", "internal-harness-validation", "The resolved harness satisfies the default Gradient harness contract.", start)
	result.Evaluator = "validateHarness"
	result.ArtifactRef = ".gradient/harness/resolution.json"
	results = append(results, result)
	fmt.Println("PASS harness default contract")
	targetEvalPack := filepath.Join(".gradient", "evals", "target-harness.json")
	if exists(targetEvalPack) {
		targetResults, err := evaluateTargetRepoEvalPack(targetEvalPack)
		if err != nil {
			return err
		}
		results = append(results, targetResults...)
		for _, result := range targetResults {
			fmt.Printf("PASS target repo eval %s/%s\n", result.Suite, result.ID)
		}
	}
	coreRoot, coreReason := evalCoreRoot()
	if os.Getenv("GRADIENT_SKIP_WORKSPACE_REGRESSIONS") == "1" {
		fmt.Println("SKIP core workspace regressions: GRADIENT_SKIP_WORKSPACE_REGRESSIONS=1")
	} else if coreRoot == "" {
		fmt.Println("SKIP core workspace regressions: " + coreReason)
	} else {
		if reportPath == "" && !noReport {
			reportPath = filepath.Join(".gradient", "evals", "reports", "eval-report-"+stamp()+".json")
		}
		artifactDir := ""
		if reportPath != "" {
			artifactDir = filepath.Join(filepath.Dir(reportPath), strings.TrimSuffix(filepath.Base(reportPath), filepath.Ext(reportPath))+"-artifacts")
		}
		var err error
		qualityResults, err := evaluateGradientQualityFixtures("evals/gradient-quality-fixtures.json", artifactDir)
		if err != nil {
			return err
		}
		results = append(results, qualityResults...)
		for _, result := range qualityResults {
			fmt.Printf("PASS quality gate %s/%s\n", result.Suite, result.ID)
		}
		for _, script := range []string{"scripts/test-native-harness.sh", "scripts/test-evidence-truth.sh", "scripts/test-work-v1.sh", "scripts/test-workspace-adoption.sh", "scripts/test-workspace-upgrade.sh", "scripts/test-target-eval-scope.sh", "scripts/test-progressive-init.sh", "scripts/test-tailored-repo-init.sh", "scripts/test-tailoring-generality.sh", "scripts/test-readiness-report.sh", "scripts/test-global-cli-smoke.sh"} {
			path := filepath.Join(coreRoot, script)
			start := time.Now()
			out, err := exec.Command(path).CombinedOutput()
			if err != nil {
				fmt.Print(string(out))
				return fmt.Errorf("%s failed: %w", path, err)
			}
			result := passEval(slug(strings.TrimSuffix(filepath.Base(script), filepath.Ext(script))), "core-workspace-regression", "Policy", "Policy/Eval", "gradient-core", "local-command", "Gradient core regression script passed: "+filepath.Base(script), start)
			result.Command = script
			if artifactDir != "" {
				result.ArtifactRef = writeEvalCommandArtifact(artifactDir, result, out, 0)
			}
			results = append(results, result)
			fmt.Printf("PASS core workspace regression %s\n", filepath.Base(script))
		}
	}
	if reportPath != "" {
		if coreRoot == "" {
			return errors.New("eval report requested, but Gradient quality gates only run in the core checkout")
		}
		if err := writeEvalReport(reportPath, results); err != nil {
			return err
		}
		fmt.Println("wrote eval report " + reportPath)
	}
	fmt.Println("gradient evals passed")
	return nil
}

func cmdEvalList(args []string) error {
	if len(args) != 0 {
		return errors.New("usage: gradient eval list")
	}
	paths := glob(".gradient/evals/reports/*.json")
	if len(paths) == 0 {
		fmt.Println("no eval reports found")
		return nil
	}
	fmt.Println("id\tcreated_at\tresults\tpath")
	for _, path := range paths {
		var report anymap
		if err := readJSON(path, &report); err != nil {
			return err
		}
		fmt.Printf("%s\t%s\t%d\t%s\n", report["id"], report["created_at"], len(anySlice(report["results"])), path)
	}
	return nil
}

func cmdEvalShow(args []string) error {
	if len(args) > 1 {
		return errors.New("usage: gradient eval show [latest|path]")
	}
	target := "latest"
	if len(args) == 1 {
		target = args[0]
	}
	path := target
	if target == "" || target == "latest" {
		paths := glob(".gradient/evals/reports/*.json")
		if len(paths) == 0 {
			return errors.New("no eval reports found")
		}
		path = paths[len(paths)-1]
	} else if !exists(path) {
		candidate := filepath.Join(".gradient/evals/reports", target)
		if !strings.HasSuffix(candidate, ".json") {
			candidate += ".json"
		}
		if !exists(candidate) {
			return fmt.Errorf("eval report not found: %s", target)
		}
		path = candidate
	}
	var report anymap
	if err := readJSON(path, &report); err != nil {
		return err
	}
	fmt.Printf("report: %s\ncreated_at: %s\nrunner: %s\npath: %s\n", report["id"], report["created_at"], report["runner"], path)
	pass, fail, unverified := 0, 0, 0
	for _, raw := range anySlice(report["results"]) {
		result := obj(raw)
		switch asString(result["status"]) {
		case "pass":
			pass++
		case "fail":
			fail++
		default:
			unverified++
		}
	}
	fmt.Printf("results: %d pass, %d fail, %d unverified\n\n", pass, fail, unverified)
	for _, raw := range anySlice(report["results"]) {
		result := obj(raw)
		fmt.Printf("[%s] %s/%s (%s, %s)\n", result["status"], result["suite"], result["id"], result["module"], result["scope"])
		if command := asString(result["command"]); command != "" {
			fmt.Printf("  command: %s\n", command)
		}
		if evaluator := asString(result["evaluator"]); evaluator != "" {
			fmt.Printf("  evaluator: %s\n", evaluator)
		}
		if duration, ok := result["duration_ms"].(float64); ok {
			fmt.Printf("  duration_ms: %.0f\n", duration)
		}
		if artifact := asString(result["artifact_ref"]); artifact != "" {
			fmt.Printf("  artifact: %s\n", artifact)
		}
		fmt.Printf("  summary: %s\n\n", result["summary"])
	}
	return nil
}

type evalResult struct {
	ID             string   `json:"id"`
	Suite          string   `json:"suite"`
	Module         string   `json:"module"`
	LifecycleStage string   `json:"lifecycle_stage,omitempty"`
	Scope          string   `json:"scope,omitempty"`
	Runner         string   `json:"runner"`
	Command        string   `json:"command,omitempty"`
	Evaluator      string   `json:"evaluator,omitempty"`
	Status         string   `json:"status"`
	Summary        string   `json:"summary"`
	ArtifactRef    string   `json:"artifact_ref,omitempty"`
	DurationMS     int64    `json:"duration_ms,omitempty"`
	Score          *float64 `json:"score,omitempty"`
}

func passEval(id, suite, module, stage, scope, runner, summary string, start time.Time) evalResult {
	return evalResult{
		ID:             id,
		Suite:          suite,
		Module:         module,
		LifecycleStage: stage,
		Scope:          scope,
		Runner:         runner,
		Status:         "pass",
		Summary:        summary,
		DurationMS:     durationMS(start),
	}
}

func evaluateGradientQualityFixtures(path, artifactDir string) ([]evalResult, error) {
	var root anymap
	if err := readJSON(path, &root); err != nil {
		return nil, err
	}
	var results []evalResult
	for _, suiteAny := range anySlice(root["suites"]) {
		suite := obj(suiteAny)
		suiteID := asString(suite["id"])
		module := defaultString(asString(suite["module"]), "Policy")
		stage := defaultString(asString(suite["policy_stage"]), "Policy/Eval")
		if suiteID == "" {
			return nil, fmt.Errorf("%s has suite without id", path)
		}
		for _, caseAny := range anySlice(suite["cases"]) {
			c := obj(caseAny)
			id := asString(c["id"])
			runner := asString(c["runner"])
			if id == "" || runner == "" {
				return nil, fmt.Errorf("%s suite %s has case without id or runner", path, suiteID)
			}
			start := time.Now()
			result := passEval(id, suiteID, module, stage, "gradient-core", runner, defaultString(asString(c["summary"]), id), start)
			switch runner {
			case "local-command":
				command := asString(c["command"])
				if command == "" {
					return nil, fmt.Errorf("%s/%s missing command", suiteID, id)
				}
				result.Command = command
				out, err := exec.Command("sh", "-c", command).CombinedOutput()
				result.DurationMS = durationMS(start)
				if artifactDir != "" {
					status := 0
					if err != nil {
						status = 1
					}
					result.ArtifactRef = writeEvalCommandArtifact(artifactDir, result, out, status)
				}
				if err != nil {
					return nil, fmt.Errorf("quality gate %s/%s failed: %w\n%s", suiteID, id, err, string(out))
				}
			case "internal-readiness-fixtures":
				fixturePath := defaultString(asString(c["path"]), "evals/readiness-fixtures.json")
				if err := evaluateReadinessFixtures(fixturePath); err != nil {
					return nil, fmt.Errorf("quality gate %s/%s failed: %w", suiteID, id, err)
				}
				result.DurationMS = durationMS(start)
				result.Evaluator = "evaluateReadinessFixtures"
				result.ArtifactRef = fixturePath
			default:
				return nil, fmt.Errorf("quality gate %s/%s has unknown runner %q", suiteID, id, runner)
			}
			results = append(results, result)
		}
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("%s has no quality gates", path)
	}
	return results, nil
}

func evaluateTargetRepoEvalPack(path string) ([]evalResult, error) {
	var pack anymap
	if err := readJSON(path, &pack); err != nil {
		return nil, err
	}
	sourceScan := defaultString(asString(pack["source_scan"]), ".gradient/init/repo-scan.json")
	var scan anymap
	if err := readJSON(sourceScan, &scan); err != nil {
		return nil, fmt.Errorf("%s references unreadable source scan %s: %w", path, sourceScan, err)
	}
	var results []evalResult
	for _, suiteAny := range anySlice(pack["suites"]) {
		suite := obj(suiteAny)
		suiteID := asString(suite["id"])
		module := defaultString(asString(suite["module"]), "Policy")
		stage := defaultString(asString(suite["policy_stage"]), "Policy/Eval")
		if suiteID == "" {
			return nil, fmt.Errorf("%s has suite without id", path)
		}
		for _, caseAny := range anySlice(suite["cases"]) {
			c := obj(caseAny)
			id := asString(c["id"])
			runner := asString(c["runner"])
			evaluator := asString(c["evaluator"])
			if id == "" || runner == "" || evaluator == "" {
				return nil, fmt.Errorf("%s suite %s has case without id, runner, or evaluator", path, suiteID)
			}
			if runner != "internal-target-repo-eval" {
				return nil, fmt.Errorf("target eval %s/%s has unsupported runner %q", suiteID, id, runner)
			}
			start := time.Now()
			if err := runTargetRepoEvaluator(evaluator, pack, scan); err != nil {
				return nil, fmt.Errorf("target eval %s/%s failed: %w", suiteID, id, err)
			}
			result := passEval(id, suiteID, module, stage, "target-repo", runner, defaultString(asString(c["summary"]), id), start)
			result.Evaluator = evaluator
			result.ArtifactRef = path
			results = append(results, result)
		}
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("%s has no target repo eval cases", path)
	}
	return results, nil
}

func runTargetRepoEvaluator(evaluator string, pack, scan anymap) error {
	switch evaluator {
	case "repo-scan-guidance-grounding":
		return evalRepoScanGuidanceGrounding(scan)
	case "repo-product-gate-source":
		return evalRepoProductGateSource(scan)
	case "repo-gradient-product-gate-separation":
		return evalRepoGradientProductGateSeparation(scan)
	case "repo-subagent-iteration-contract":
		return evalRepoSubagentIterationContract(pack)
	default:
		return fmt.Errorf("unknown target repo evaluator %q", evaluator)
	}
}

func evalRepoScanGuidanceGrounding(scan anymap) error {
	guidance, err := repoGuidanceText()
	if err != nil {
		return err
	}
	var evidence []string
	evidence = append(evidence, stringSlice(scan["languages"])...)
	evidence = append(evidence, stringSlice(scan["package_manifests"])...)
	evidence = append(evidence, stringSlice(scan["docs"])...)
	evidence = append(evidence, stringSlice(scan["ci"])...)
	evidence = append(evidence, asString(scan["harness_strategy"]))
	for _, item := range evidence {
		if item != "" && strings.Contains(guidance, item) {
			return nil
		}
	}
	return errors.New("generated guidance does not cite detected repo scan evidence")
}

func evalRepoProductGateSource(scan anymap) error {
	guidance, err := repoGuidanceText()
	if err != nil {
		return err
	}
	gates := stringSlice(scan["product_gates"])
	if len(gates) == 0 {
		if strings.Contains(guidance, "No product verification command detected") {
			return nil
		}
		return errors.New("sparse repo lacks conservative no-product-gate guidance")
	}
	for _, gate := range gates {
		if strings.Contains(guidance, gate) {
			return nil
		}
	}
	return fmt.Errorf("generated guidance does not include any detected product gate: %s", strings.Join(gates, ", "))
}

func evalRepoGradientProductGateSeparation(scan anymap) error {
	guidance, err := repoGuidanceText()
	if err != nil {
		return err
	}
	if !strings.Contains(guidance, "This is not a substitute for the product gate") {
		return errors.New("guidance does not separate Gradient validation from product verification")
	}
	for _, gate := range stringSlice(scan["product_gates"]) {
		if gate == "gradient validate" || gate == "./scripts/gradient.sh validate" {
			return errors.New("Gradient validation was recorded as a target product gate")
		}
	}
	return nil
}

func evalRepoSubagentIterationContract(pack anymap) error {
	promotion := obj(pack["promotion"])
	if asString(promotion["state"]) == "" || promotion["approval_required"] != true {
		return errors.New("target eval pack must remain draft until Policy and reviewer approval")
	}
	iter := obj(pack["subagent_iteration"])
	if asString(iter["dispatch"]) == "" {
		return errors.New("target eval pack does not declare a dispatch mode")
	}
	if _, ok := iter["max_rounds"].(float64); !ok {
		if _, ok := iter["max_rounds"].(int); !ok {
			return errors.New("target eval pack does not bound subagent iteration rounds")
		}
	}
	required := map[string]bool{"eval-designer": false, "eval-implementer": false, "eval-tester": false, "eval-critic": false}
	for _, laneAny := range anySlice(iter["lanes"]) {
		id := asString(obj(laneAny)["id"])
		if _, ok := required[id]; ok {
			required[id] = true
		}
	}
	var missing []string
	for id, ok := range required {
		if !ok {
			missing = append(missing, id)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		return fmt.Errorf("target eval pack missing subagent lanes: %s", strings.Join(missing, ", "))
	}
	for _, suiteAny := range anySlice(pack["suites"]) {
		for _, caseAny := range anySlice(obj(suiteAny)["cases"]) {
			c := obj(caseAny)
			if len(stringSlice(c["source_anchors"])) == 0 {
				return fmt.Errorf("target eval case %s lacks source anchors", asString(c["id"]))
			}
			if len(stringSlice(c["failure_classes"])) == 0 {
				return fmt.Errorf("target eval case %s lacks failure classes", asString(c["id"]))
			}
		}
	}
	return nil
}

func repoGuidanceText() (string, error) {
	for _, path := range []string{"AGENTS.gradient.md", "AGENTS.md"} {
		b, err := os.ReadFile(path)
		if err == nil {
			return string(b), nil
		}
	}
	return "", errors.New("no AGENTS.gradient.md or AGENTS.md guidance found")
}

func writeEvalCommandArtifact(dir string, result evalResult, out []byte, exitStatus int) string {
	_ = os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, slug(result.Suite+"-"+result.ID)+".txt")
	body := strings.Builder{}
	body.WriteString("suite: " + result.Suite + "\n")
	body.WriteString("id: " + result.ID + "\n")
	body.WriteString("module: " + result.Module + "\n")
	body.WriteString("scope: " + result.Scope + "\n")
	if result.Command != "" {
		body.WriteString("command: " + result.Command + "\n")
	}
	body.WriteString(fmt.Sprintf("exit_status: %d\n", exitStatus))
	body.WriteString("assertion: " + result.Summary + "\n")
	body.WriteString("\n--- output ---\n")
	body.Write(out)
	if len(out) == 0 || out[len(out)-1] != '\n' {
		body.WriteByte('\n')
	}
	_ = os.WriteFile(path, []byte(body.String()), 0o644)
	return path
}

func writeEvalReport(path string, results []evalResult) error {
	id := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	report := anymap{
		"$schema":    "../../../schemas/eval-report.schema.json",
		"id":         id,
		"created_at": now(),
		"runner":     "gradient",
		"results":    results,
	}
	return writeJSON(path, report)
}

func durationMS(start time.Time) int64 {
	if start.IsZero() {
		return 0
	}
	return time.Since(start).Milliseconds()
}

func evalCoreRoot() (string, string) {
	if configured := os.Getenv("GRADIENT_CORE_ROOT"); configured != "" {
		clean := filepath.Clean(os.ExpandEnv(configured))
		if isGradientCore(clean) {
			return clean, "configured by GRADIENT_CORE_ROOT"
		}
		return "", "GRADIENT_CORE_ROOT is not a Gradient core checkout"
	}
	if isGradientCore(root) {
		return root, "current checkout is Gradient core"
	}
	return "", "current repo is an initialized target workspace, not Gradient core"
}

func isGradientCore(dir string) bool {
	required := []string{
		"docs/architecture.md",
		"docs/module-contracts.md",
		"harness/default/manifest.json",
		"cmd/gradient/main.go",
	}
	for _, path := range required {
		if !exists(filepath.Join(dir, path)) {
			return false
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, "README.md"))
	return err == nil && strings.Contains(string(b), "Gradient is an opinionated operating package")
}

func in(s string, xs ...string) bool {
	for _, x := range xs {
		if s == x {
			return true
		}
	}
	return false
}

func containsString(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

func resolveWork(selector string, includeDone bool) (string, anymap, string, error) {
	if exists(selector) {
		fm, body, err := splitDoc(selector)
		return selector, fm, body, err
	}
	var matches []string
	for _, path := range workPaths(includeDone) {
		fm, _, err := splitDoc(path)
		if err != nil {
			return "", nil, "", err
		}
		id := asString(fm["id"])
		if id == selector || strings.HasPrefix(id, selector) {
			matches = append(matches, path)
		}
	}
	if len(matches) == 0 {
		return "", nil, "", fmt.Errorf("no work item found for %s", selector)
	}
	if len(matches) > 1 {
		return "", nil, "", fmt.Errorf("ambiguous work item %s: %s", selector, strings.Join(matches, ", "))
	}
	fm, body, err := splitDoc(matches[0])
	return matches[0], fm, body, err
}

func cmdWork(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: gradient work <list|next|show|adopt|claim|ready|block|fail>")
	}
	cmd, args := args[0], args[1:]
	switch cmd {
	case "list":
		if len(args) != 0 && !(len(args) == 2 && args[0] == "--status") {
			return errors.New("usage: gradient work list [--status <status>|all]")
		}
		status := "ready"
		if len(args) == 2 && args[0] == "--status" {
			status = args[1]
		}
		fmt.Println("id\tstatus\tstage\tmodule\towner\tblocked\ttitle\tpath")
		items, err := sortedWorkItems(true)
		if err != nil {
			return err
		}
		for _, item := range items {
			path, fm := item.path, item.fm
			if status != "all" && asString(fm["status"]) != status {
				continue
			}
			owner := defaultString(asString(fm["owner"]), "-")
			module := defaultString(asString(fm["module"]), "-")
			blocked := "-"
			if blockers := blockingDependencies(fm); len(blockers) > 0 {
				blocked = strings.Join(blockers, ",")
			}
			fmt.Printf("%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", fm["id"], fm["status"], fm["lifecycle_stage"], module, owner, blocked, fm["title"], path)
		}
	case "next":
		if len(args) != 0 && !(len(args) == 1 && args[0] == "--explain") {
			return errors.New("usage: gradient work next [--explain]")
		}
		explain := len(args) == 1 && args[0] == "--explain"
		items, err := sortedWorkItems(false)
		if err != nil {
			return err
		}
		for _, item := range items {
			fm := item.fm
			if asString(fm["status"]) != "ready" || sourceAuthority(fm) == "external" || len(blockingDependencies(fm)) > 0 {
				continue
			}
			if explain {
				fmt.Printf("%s\t%s\tstage=%s\tmodule=%s\tpath=%s\n", fm["id"], fm["title"], fm["lifecycle_stage"], defaultString(asString(fm["module"]), "-"), item.path)
				fmt.Println("reason: first ready item after dependency filtering, sorted by lifecycle stage then id")
			} else {
				fmt.Println(fm["id"])
			}
			return nil
		}
		return errors.New("no unblocked ready work items")
	case "show":
		if len(args) != 1 {
			return errors.New("usage: gradient work show <id|path>")
		}
		path, fm, body, err := resolveWork(args[0], true)
		if err != nil {
			return err
		}
		fmt.Printf("# %s: %s\nstatus: %s\nstage: %s\nmodule: %s\nowner: %s\nlabels: %s\ndependencies: %s\nblocked_by: %s\nsource: %s\npath: %s\n\n", fm["id"], fm["title"], fm["status"], fm["lifecycle_stage"], defaultString(asString(fm["module"]), "-"), defaultString(asString(fm["owner"]), "-"), joinOrDash(stringSlice(fm["labels"])), joinOrDash(stringSlice(fm["dependencies"])), joinOrDash(blockingDependencies(fm)), renderWorkSource(fm), path)
		fmt.Println("Acceptance:")
		for _, item := range stringSlice(fm["acceptance"]) {
			fmt.Println("- " + item)
		}
		fmt.Println("\nEvidence required:")
		for _, item := range stringSlice(fm["evidence_required"]) {
			fmt.Println("- " + item)
		}
		if strings.TrimSpace(body) != "" {
			fmt.Println("\n" + strings.TrimRight(body, "\n"))
		}
	case "claim", "ready", "block", "fail":
		if len(args) < 1 {
			return fmt.Errorf("usage: gradient work %s <id|path> [owner]", cmd)
		}
		path, fm, body, err := resolveWork(args[0], true)
		if err != nil {
			return err
		}
		switch cmd {
		case "claim":
			if sourceAuthority(fm) == "external" {
				return fmt.Errorf("%s is sourced from %s; update lease/status in the source tracker or route a local Gradient work item", fm["id"], asString(obj(fm["source"])["type"]))
			}
			if len(blockingDependencies(fm)) > 0 {
				return fmt.Errorf("%s blocked by dependencies: %s", fm["id"], strings.Join(blockingDependencies(fm), ", "))
			}
			fm["status"] = "leased"
			fm["owner"] = defaultString(asString(fm["owner"]), "local-operator")
			if len(args) > 1 {
				fm["owner"] = args[1]
			}
		case "ready":
			if sourceAuthority(fm) == "external" {
				return fmt.Errorf("%s is sourced from %s; update status in the source tracker or route a local Gradient work item", fm["id"], asString(obj(fm["source"])["type"]))
			}
			fm["status"] = "ready"
		case "block":
			if sourceAuthority(fm) == "external" {
				return fmt.Errorf("%s is sourced from %s; update status in the source tracker or route a local Gradient work item", fm["id"], asString(obj(fm["source"])["type"]))
			}
			fm["status"] = "blocked"
		case "fail":
			if sourceAuthority(fm) == "external" {
				return fmt.Errorf("%s is sourced from %s; update status in the source tracker or route a local Gradient work item", fm["id"], asString(obj(fm["source"])["type"]))
			}
			fm["status"] = "failed"
		}
		if err := writeDoc(path, fm, body); err != nil {
			return err
		}
		fmt.Println(path)
	case "adopt":
		if len(args) != 1 {
			return errors.New("usage: gradient work adopt <backlog-dir>")
		}
		return adoptBacklog(args[0])
	default:
		return fmt.Errorf("unknown work command: %s", cmd)
	}
	return nil
}

type workListItem struct {
	path string
	fm   anymap
}

func sortedWorkItems(includeDone bool) ([]workListItem, error) {
	var items []workListItem
	for _, path := range workPaths(includeDone) {
		fm, _, err := splitDoc(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		items = append(items, workListItem{path: path, fm: fm})
	}
	sort.SliceStable(items, func(i, j int) bool {
		ai, aj := items[i], items[j]
		si, sj := lifecycleRank(asString(ai.fm["lifecycle_stage"])), lifecycleRank(asString(aj.fm["lifecycle_stage"]))
		if si != sj {
			return si < sj
		}
		return asString(ai.fm["id"]) < asString(aj.fm["id"])
	})
	return items, nil
}

func lifecycleRank(stage string) int {
	order := []string{"Intent", "Work Graph", "Fleet Run", "Evidence", "Policy/Eval", "Feedback"}
	for i, s := range order {
		if stage == s {
			return i
		}
	}
	return len(order)
}

func blockingDependencies(fm anymap) []string {
	var blockers []string
	for _, dep := range stringSlice(fm["dependencies"]) {
		_, depFM, _, err := resolveWork(dep, true)
		if err != nil || asString(depFM["status"]) != "done" {
			blockers = append(blockers, dep)
		}
	}
	return blockers
}

func renderWorkSource(fm anymap) string {
	source := obj(fm["source"])
	if len(source) == 0 {
		return "-"
	}
	parts := []string{}
	for _, key := range []string{"type", "id", "path", "url"} {
		if val := asString(source[key]); val != "" {
			parts = append(parts, key+"="+val)
		}
	}
	return strings.Join(parts, " ")
}

func sourceAuthority(fm anymap) string {
	switch asString(obj(fm["source"])["type"]) {
	case "", "gradient-feedback", "gradient-readiness":
		return "local"
	default:
		return "external"
	}
}

func defaultString(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func adoptBacklog(dir string) error {
	fmt.Println("path\taction\tstatus\tnotes")
	for _, path := range append(glob(filepath.Join(dir, "*.md")), glob(filepath.Join(dir, "_done", "*.md"))...) {
		name := filepath.Base(path)
		if !regexp.MustCompile(`^[0-9][0-9][0-9]-.*\.md$`).MatchString(name) {
			fmt.Printf("%s\tskip\t-\tnon-ticket markdown\n", path)
			continue
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.HasPrefix(string(b), "---\n") {
			fmt.Printf("%s\tpreserve\t-\talready has frontmatter\n", path)
			continue
		}
		status := "ready"
		if strings.Contains(path, string(filepath.Separator)+"_done"+string(filepath.Separator)) {
			status = "done"
		}
		id := strings.TrimSuffix(name, ".md")
		title := strings.TrimPrefix(strings.SplitN(string(b), "\n", 2)[0], "# ")
		if title == "" {
			title = strings.ReplaceAll(id, "-", " ")
		}
		fm := anymap{
			"id":                id,
			"title":             title,
			"status":            status,
			"lifecycle_stage":   "Intent",
			"acceptance":        []string{"Gradient can preserve and track this adopted work item."},
			"evidence_required": []string{"gradient work show " + id},
		}
		if err := writeDoc(path, fm, string(b)); err != nil {
			return err
		}
		fmt.Printf("%s\tadopt\t%s\tadded Gradient frontmatter\n", path, status)
	}
	return nil
}

func cmdContext(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: gradient context <repo|private-smoke> <query>")
	}
	mode := args[0]
	query := strings.Join(args[1:], " ")
	id := fmt.Sprintf("context-%s-%s-%s", mode, slug(query), stamp())
	profile, _ := loadProfile("gradient.yaml")
	var items []anymap
	if mode == "repo" {
		repoDocs := configuredContextSource(profile, "repo-docs", "repo_doc")
		items = []anymap{
			contextItemFromSource(id, "architecture", "procedure", "Gradient follows one lifecycle: Intent -> Work Graph -> Fleet Run -> Evidence -> Policy/Eval -> Feedback.", repoDocs, "docs/architecture.md"),
			contextItemFromSource(id, "module-contracts", "requirement", "Evidence packets link Work, Harness, Fleet, Context, verification artifacts, trace references, unverified claims, reviewer risks, and Policy outcomes.", repoDocs, "docs/module-contracts.md"),
		}
	} else if mode == "private-smoke" {
		privateSmoke := configuredContextSource(profile, "local-private-smoke", "synthetic_private_source")
		items = []anymap{
			contextItemFromSource(id, "private-adapter", "procedure", "Synthetic private-source item proving the adapter shape. Real private source content must stay outside committed Gradient artifacts.", privateSmoke, "examples/sources.local.example.yaml"),
		}
	} else {
		return fmt.Errorf("unknown context command: %s", mode)
	}
	path := filepath.Join(".gradient/context", id+".json")
	if err := writeJSON(path, anymap{"$schema": "../../schemas/context-bundle.schema.json", "schema_version": 1, "id": id, "scope": "repo", "mode": "assist", "query": query, "budget": anymap{"max_items": len(items), "max_bytes": 24000}, "items": items}); err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}

func configuredContextSource(profile anymap, preferredID, kind string) anymap {
	context := obj(profile["context"])
	if rawSources, ok := context["sources"].([]any); ok {
		for _, raw := range rawSources {
			source := obj(raw)
			if asString(source["id"]) == preferredID {
				return source
			}
		}
		for _, raw := range rawSources {
			source := obj(raw)
			if asString(source["kind"]) == kind {
				return source
			}
		}
	}
	return anymap{"id": preferredID, "kind": kind, "permission_label": "public-safe"}
}

func contextItemFromSource(id, suffix, typ, body string, source anymap, uri string) anymap {
	return contextItem(id, suffix, typ, body, asString(source["id"]), asString(source["kind"]), uri, defaultString(asString(source["permission_label"]), "public-safe"))
}

func contextItem(id, suffix, typ, body, adapter, kind, source, perm string) anymap {
	return anymap{
		"id":   id + "-" + suffix,
		"type": typ,
		"body": body,
		"source": anymap{
			"adapter": adapter,
			"kind":    kind,
			"uri":     source,
			"version": "git-worktree",
		},
		"provenance": anymap{
			"collected_at":      now(),
			"collected_by":      "gradient",
			"extraction_method": "synthetic-or-local-summary",
		},
		"freshness": anymap{
			"status":     "current",
			"checked_at": now(),
		},
		"permission_labels": []string{perm},
		"redaction_status":  "none",
		"citations":         []anymap{{"label": source, "uri": source}},
	}
}

func cmdFleet(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: gradient fleet <normalize-board|start|status|complete|abort>")
	}
	switch args[0] {
	case "status":
		runs := glob(".gradient/runs/*/run.json")
		if len(args) > 1 {
			runs = []string{filepath.Join(".gradient/runs", args[1], "run.json")}
		}
		for _, path := range runs {
			var r anymap
			if err := readJSON(path, &r); err != nil {
				return err
			}
			fmt.Printf("%s\t%s\t%s\t%s\t%s\n", r["id"], r["layer"], r["status"], r["backend"], path)
		}
	case "start":
		if len(args) < 2 {
			return errors.New("usage: gradient fleet start <work-id|path>")
		}
		_, fm, _, err := resolveWork(args[1], false)
		if err != nil {
			return err
		}
		id := "run-" + slug(asString(fm["id"])) + "-" + stamp()
		run := anymap{"$schema": "../../../schemas/fleet-run.schema.json", "id": id, "layer": "run-ledger", "backend": "codex-local", "status": "running", "work_item_ids": []string{asString(fm["id"])}, "harness_id": "local", "operator": "local-supervised", "started_at": now(), "events": []anymap{{"type": "start", "at": now(), "summary": "Started local supervised run ledger."}}, "artifacts": []string{}, "trace_refs": []anymap{}, "slot_id": "local-1", "workflow_prompt_version": "local-supervised-v0"}
		path := filepath.Join(".gradient/runs", id, "run.json")
		if err := writeJSON(path, run); err != nil {
			return err
		}
		fmt.Println(id)
	case "complete", "abort":
		if len(args) < 2 {
			return fmt.Errorf("usage: gradient fleet %s <run-id>", args[0])
		}
		path := filepath.Join(".gradient/runs", args[1], "run.json")
		var r anymap
		if err := readJSON(path, &r); err != nil {
			return err
		}
		status := "succeeded"
		eventType := "complete"
		summary := "Completed local supervised run ledger."
		if args[0] == "abort" {
			status = "aborted"
			eventType = "abort"
			summary = "Aborted local supervised run ledger."
		}
		r["status"] = status
		r["ended_at"] = now()
		events := []any{}
		if raw, ok := r["events"].([]any); ok {
			events = raw
		}
		r["events"] = append(events, anymap{"type": eventType, "at": now(), "summary": summary})
		if err := writeJSON(path, r); err != nil {
			return err
		}
		fmt.Println(path)
	case "normalize-board":
		if len(args) != 2 {
			return errors.New("usage: gradient fleet normalize-board <json>")
		}
		var board anymap
		if err := readJSON(args[1], &board); err != nil {
			return err
		}
		out := filepath.Join(".gradient/fleet", strings.TrimSuffix(filepath.Base(args[1]), filepath.Ext(args[1]))+".normalized-work.json")
		return writeJSON(out, board)
	default:
		return fmt.Errorf("unknown fleet command: %s", args[0])
	}
	return nil
}

func cmdTrace(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: gradient trace <status|attach>")
	}
	switch args[0] {
	case "status":
		ok := "missing"
		if _, err := exec.LookPath("raindrop"); err == nil {
			ok = "available"
		}
		record := anymap{"backend": "raindrop", "status": ok, "checked_at": now(), "redaction": "redacted-export"}
		path := filepath.Join(".gradient/traces", "raindrop-status-"+stamp()+".json")
		if err := writeJSON(path, record); err != nil {
			return err
		}
		fmt.Printf("raindrop: %s\n%s\n", ok, path)
	case "attach":
		if len(args) < 4 {
			return errors.New("usage: gradient trace attach <evidence.json> <backend> <trace-id> [artifact-path]")
		}
		path, backend, traceID := args[1], args[2], args[3]
		artifact := ""
		if len(args) > 4 {
			artifact = args[4]
		}
		var ev anymap
		if err := readJSON(path, &ev); err != nil {
			return err
		}
		refs := []any{}
		if raw, ok := ev["trace_refs"].([]any); ok {
			refs = raw
		}
		refs = append(refs, anymap{"backend": backend, "trace_id": traceID, "artifact_path": artifact, "redaction": "redacted-export", "summary": "Attached public-safe trace reference."})
		ev["trace_refs"] = refs
		if err := writeJSON(path, ev); err != nil {
			return err
		}
		fmt.Println(path)
	default:
		return fmt.Errorf("unknown trace command: %s", args[0])
	}
	return nil
}

func cmdCapture(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: gradient capture backlog.d/<id>.md")
	}
	workPath, work, _, err := resolveWork(args[0], true)
	if err != nil {
		return err
	}
	id := asString(work["id"])
	ts := stamp()
	runID, contextID, evidenceID, policyID, feedbackID := "run-"+slug(id)+"-"+ts, "context-"+slug(id)+"-"+ts, "evidence-"+slug(id)+"-"+ts, "policy-"+slug(id)+"-"+ts, "feedback-"+slug(id)+"-"+ts
	artifactDir := filepath.Join(".gradient/runs", runID, "artifacts")
	_ = mustDir(artifactDir)
	statusOut, _ := exec.Command("git", "status", "--short").CombinedOutput()
	diffOut, _ := exec.Command("git", "diff", "--stat").CombinedOutput()
	valOut, valErr := exec.Command("./scripts/gradient.sh", "validate").CombinedOutput()
	os.WriteFile(filepath.Join(artifactDir, "git-status.txt"), append(statusOut, '\n'), 0o644)
	os.WriteFile(filepath.Join(artifactDir, "git-diff-stat.txt"), append(diffOut, '\n'), 0o644)
	os.WriteFile(filepath.Join(artifactDir, "validate.txt"), append(valOut, '\n'), 0o644)
	verification := []anymap{{"command": "gradient validate", "kind": "gradient-validation", "status": commandStatus(valErr), "summary": "Validation output captured during evidence capture."}}
	evalResults := []anymap{{"id": "eval-local-validation-gate", "runner": "gradient", "suite": "local-validation", "status": commandStatus(valErr), "artifact_ref": filepath.Join(artifactDir, "validate.txt"), "summary": "Local validation gate result captured as policy input."}}
	requiredArtifacts := []anymap{{"kind": "validation", "path": filepath.Join(artifactDir, "validate.txt"), "summary": "Validation output."}}
	requiredEvidenceFailed := false
	for _, required := range stringSlice(work["evidence_required"]) {
		if commandSatisfiedByCurrentCapture(required, workPath) {
			verification = append(verification, anymap{"command": required, "kind": "repo-gate", "status": "pass", "summary": "Required evidence satisfied by this capture run."})
			evalResults = append(evalResults, anymap{"id": "eval-required-evidence-" + slug(required), "runner": "gradient", "suite": "work-required-evidence", "status": "pass", "artifact_ref": filepath.Join(artifactDir, "validate.txt"), "summary": required})
			continue
		}
		command, ok := evidenceCommand(required)
		if !ok || command == "gradient validate" {
			continue
		}
		out, err := runEvidenceCommand(command)
		if err != nil {
			requiredEvidenceFailed = true
		}
		artifact := filepath.Join(artifactDir, "evidence-"+slug(command)+".txt")
		_ = os.WriteFile(artifact, append(out, '\n'), 0o644)
		verification = append(verification, anymap{"command": command, "kind": "repo-gate", "status": commandStatus(err), "summary": "Required evidence command captured from work item."})
		evalResults = append(evalResults, anymap{"id": "eval-required-evidence-" + slug(command), "runner": "local-command", "suite": "work-required-evidence", "status": commandStatus(err), "artifact_ref": artifact, "summary": command})
		requiredArtifacts = append(requiredArtifacts, anymap{"kind": "required-evidence", "path": artifact, "summary": command})
	}
	contextItems := []anymap{contextItem(contextID, "work", "requirement", strings.Join(stringSlice(work["acceptance"]), "; "), "gradient-work", "work_item", workPath, "public-safe")}
	if exists("docs/architecture.md") {
		contextItems = append(contextItems, contextItem(contextID, "architecture", "procedure", "Repository architecture or overview context.", "repo-docs", "repo_doc", "docs/architecture.md", "public-safe"))
	}
	context := anymap{"$schema": "../../schemas/context-bundle.schema.json", "schema_version": 1, "id": contextID, "scope": "work-run", "mode": "assist", "query": "Context for " + id, "budget": anymap{"max_items": len(contextItems), "max_bytes": 24000}, "items": contextItems}
	if err := writeJSON(filepath.Join(".gradient/context", contextID+".json"), context); err != nil {
		return err
	}
	var res anymap
	_ = readJSON(".gradient/harness/resolution.json", &res)
	runStatus := "succeeded"
	if valErr != nil {
		runStatus = "failed"
	}
	run := anymap{"$schema": "../../../schemas/fleet-run.schema.json", "id": runID, "layer": "run-ledger", "backend": "codex-local", "status": runStatus, "work_item_ids": []string{id}, "harness_id": defaultString(asString(res["id"]), "local"), "context_bundle_id": contextID, "operator": "local-supervised", "started_at": now(), "ended_at": now(), "events": []anymap{{"type": "start", "at": now(), "summary": "Captured local supervised run ledger."}, {"type": "validation", "at": now(), "summary": "Ran gradient validate."}, {"type": "complete", "at": now(), "summary": "Evidence capture completed."}}, "artifacts": []string{filepath.Join(artifactDir, "git-status.txt"), filepath.Join(artifactDir, "git-diff-stat.txt"), filepath.Join(artifactDir, "validate.txt")}, "trace_refs": []anymap{}}
	if err := writeJSON(filepath.Join(".gradient/runs", runID, "run.json"), run); err != nil {
		return err
	}
	verdict := "pass"
	gateStatus := "pass"
	acceptanceVerdict := "proven"
	if len(verification) == 1 {
		acceptanceVerdict = "partially_unverified"
	}
	if valErr != nil || requiredEvidenceFailed {
		verdict = "needs_review"
		acceptanceVerdict = "failed"
	}
	if valErr != nil {
		gateStatus = "fail"
	}
	policy := anymap{
		"$schema":            "../../schemas/policy-outcome.schema.json",
		"id":                 policyID,
		"work_item_id":       id,
		"fleet_run_id":       runID,
		"verdict":            verdict,
		"evidence_verdict":   "sufficient",
		"acceptance_verdict": acceptanceVerdict,
		"repo_gate_verdict":  gateStatus,
		"missing_evidence":   []string{},
		"required_evidence":  []anymap{{"id": "work-item", "kind": "work-item", "required_for": "close", "description": "Backlog work item with acceptance and required evidence.", "satisfied_by": []string{workPath}}, {"id": "context-bundle", "kind": "context-bundle", "required_for": "run", "description": "Run context bundle with source, provenance, freshness, permission labels, and citations.", "satisfied_by": []string{filepath.Join(".gradient/context", contextID+".json")}}, {"id": "context-citations", "kind": "citation", "required_for": "run", "description": "Every context item has at least one human-checkable citation.", "satisfied_by": []string{filepath.Join(".gradient/context", contextID+".json")}}, {"id": "context-permissions", "kind": "permission", "required_for": "run", "description": "Every context item has policy-readable permission labels.", "satisfied_by": []string{filepath.Join(".gradient/context", contextID+".json")}}, {"id": "validation", "kind": "repo-gate", "required_for": "close", "description": "Gradient validation gate output.", "satisfied_by": []string{filepath.Join(artifactDir, "validate.txt")}}},
		"reasons":            []string{"Gradient validation gate was captured as policy input.", "Evidence packet links work, run, context, artifacts, and this policy outcome.", "Context sufficiency is judged from bundle citations, freshness, and permission labels rather than from Harness prompts."},
		"eval_results":       evalResults,
		"secret_refs":        []anymap{},
	}
	if err := writeJSON(filepath.Join(".gradient/policy", policyID+".json"), policy); err != nil {
		return err
	}
	artifacts := []anymap{{"kind": "work-item", "path": workPath, "summary": asString(work["title"])}, {"kind": "harness-resolution", "path": ".gradient/harness/resolution.json", "summary": "Resolved harness contract."}, {"kind": "fleet-run", "path": filepath.Join(".gradient/runs", runID, "run.json"), "summary": "Local supervised run record."}, {"kind": "context-bundle", "path": filepath.Join(".gradient/context", contextID+".json"), "summary": "Context bundle."}, {"kind": "policy-outcome", "path": filepath.Join(".gradient/policy", policyID+".json"), "summary": "Policy outcome."}}
	artifacts = append(artifacts, requiredArtifacts...)
	evidence := anymap{"$schema": "../../schemas/evidence-packet.schema.json", "id": evidenceID, "work_item_id": id, "harness_id": defaultString(asString(res["id"]), "local"), "fleet_run_id": runID, "context_bundle_id": contextID, "policy_outcome_id": policyID, "workflow": "gradient-go", "created_at": now(), "required_artifact_kinds": []string{"work-item", "harness-resolution", "fleet-run", "context-bundle", "policy-outcome", "validation"}, "artifacts": artifacts, "verification": verification, "trace_refs": []anymap{}, "unverified_claims": []string{}, "reviewer_risks": []string{}}
	if err := writeJSON(filepath.Join(".gradient/evidence", evidenceID+".json"), evidence); err != nil {
		return err
	}
	feedback := anymap{"$schema": "../../schemas/feedback-item.schema.json", "id": feedbackID, "work_item_id": id, "source": "evidence-capture", "created_at": now(), "summary": "Evidence captured for " + id, "route": "none", "status": "captured", "refs": []string{filepath.Join(".gradient/evidence", evidenceID+".json")}}
	if err := writeJSON(filepath.Join(".gradient/feedback", feedbackID+".json"), feedback); err != nil {
		return err
	}
	fmt.Println(filepath.Join(".gradient/evidence", evidenceID+".json"))
	return nil
}

func cmdClose(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: gradient close backlog.d/<id>.md")
	}
	path, fm, body, err := resolveWork(args[0], false)
	if err != nil {
		return err
	}
	id := asString(fm["id"])
	if sourceAuthority(fm) == "external" {
		return fmt.Errorf("%s is sourced from %s; close it in the source tracker after Gradient evidence is captured", id, asString(obj(fm["source"])["type"]))
	}
	var latest string
	for _, ev := range glob(".gradient/evidence/*.json") {
		var e anymap
		_ = readJSON(ev, &e)
		if asString(e["work_item_id"]) == id {
			latest = ev
		}
	}
	if latest == "" {
		return fmt.Errorf("no evidence packet for %s", id)
	}
	if err := ensureClosePolicyProven(latest); err != nil {
		return err
	}
	fm["status"] = "done"
	fm["lifecycle_stage"] = "Feedback"
	done := filepath.Join("backlog.d/_done", filepath.Base(path))
	if err := writeDoc(done, fm, body); err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	if err := rewriteClosedWorkRefs(path, done); err != nil {
		return err
	}
	fmt.Println(done)
	return nil
}

func ensureClosePolicyProven(evidencePath string) error {
	var evidence anymap
	if err := readJSON(evidencePath, &evidence); err != nil {
		return err
	}
	policyPath := asString(evidence["policy_outcome_id"])
	if policyPath == "" {
		return fmt.Errorf("%s has no policy outcome", evidencePath)
	}
	if !strings.HasSuffix(policyPath, ".json") {
		policyPath = filepath.Join(".gradient/policy", policyPath+".json")
	}
	var policy anymap
	if err := readJSON(policyPath, &policy); err != nil {
		return err
	}
	if asString(policy["verdict"]) != "pass" || asString(policy["acceptance_verdict"]) != "proven" {
		return fmt.Errorf("cannot close %s: policy verdict=%s acceptance_verdict=%s", asString(evidence["work_item_id"]), asString(policy["verdict"]), asString(policy["acceptance_verdict"]))
	}
	return nil
}

func commandStatus(err error) string {
	if err != nil {
		return "fail"
	}
	return "pass"
}

func evidenceCommand(s string) (string, bool) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return "", false
	case strings.HasPrefix(s, "gradient capture "):
		return "", false
	case strings.HasPrefix(s, "./"):
		return s, true
	case strings.HasPrefix(s, "scripts/"):
		return s, true
	case strings.HasPrefix(s, "bin/"):
		return s, true
	case strings.HasPrefix(s, "go test "):
		return s, true
	case strings.HasPrefix(s, "gradient "):
		return s, true
	}
	return "", false
}

func commandSatisfiedByCurrentCapture(command, workPath string) bool {
	command = strings.TrimSpace(command)
	return command == "gradient capture "+workPath || command == "./scripts/gradient.sh capture "+workPath
}

func runEvidenceCommand(command string) ([]byte, error) {
	fields := strings.Fields(command)
	if len(fields) == 0 {
		return nil, errors.New("empty evidence command")
	}
	return exec.Command(fields[0], fields[1:]...).CombinedOutput()
}

func rewriteClosedWorkRefs(openPath, donePath string) error {
	for _, pattern := range []string{".gradient/context/*.json", ".gradient/evidence/*.json", ".gradient/policy/*.json", ".gradient/feedback/*.json"} {
		for _, path := range glob(pattern) {
			var v any
			if err := readJSON(path, &v); err != nil {
				return err
			}
			changed := false
			v = replaceJSONValue(v, openPath, donePath, &changed)
			if changed {
				if err := writeJSON(path, v); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func replaceJSONValue(v any, oldValue, newValue string, changed *bool) any {
	switch x := v.(type) {
	case string:
		if x == oldValue {
			*changed = true
			return newValue
		}
		return x
	case []any:
		for i, item := range x {
			x[i] = replaceJSONValue(item, oldValue, newValue, changed)
		}
		return x
	case map[string]any:
		for k, item := range x {
			x[k] = replaceJSONValue(item, oldValue, newValue, changed)
		}
		return x
	case anymap:
		for k, item := range x {
			x[k] = replaceJSONValue(item, oldValue, newValue, changed)
		}
		return x
	default:
		return v
	}
}

func cmdReport(args []string) error {
	paths := glob(".gradient/evidence/*.json")
	if len(paths) == 0 {
		return errors.New("no evidence packets found")
	}
	target := paths[len(paths)-1]
	if len(args) > 0 && args[0] != "--latest" {
		target = args[0]
	}
	var e anymap
	if err := readJSON(target, &e); err != nil {
		return err
	}
	fmt.Printf("# Gradient Evidence Report\n\nEvidence: %s\nWork: %s\nRun: %s\nPolicy: %s\n\nArtifacts:\n", e["id"], e["work_item_id"], e["fleet_run_id"], e["policy_outcome_id"])
	for _, a := range e["artifacts"].([]any) {
		m := obj(a)
		fmt.Printf("- %s: %s\n", m["kind"], m["path"])
	}
	return nil
}

func cmdFeedback(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: gradient feedback <report|list|show|route>")
	}
	switch args[0] {
	case "list":
		for _, path := range glob(".gradient/feedback/*.json") {
			var f anymap
			_ = readJSON(path, &f)
			fmt.Printf("%s\t%s\t%s\t%s\n", f["id"], f["status"], f["route"], path)
		}
	case "show":
		if len(args) != 2 {
			return errors.New("usage: gradient feedback show <id|path>")
		}
		path := args[1]
		if !exists(path) {
			for _, p := range glob(".gradient/feedback/*.json") {
				if strings.Contains(filepath.Base(p), args[1]) {
					path = p
					break
				}
			}
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fmt.Print(string(b))
	case "report":
		if len(args) < 2 {
			return errors.New("usage: gradient feedback report [--module name] [--classification type] [--severity level] --summary text [--route backlog]")
		}
		item := parseFeedbackReport(args[1:])
		if asString(item["route"]) == "backlog" {
			if err := validateFeedbackRouteInput(item); err != nil {
				return err
			}
		}
		id := "feedback-" + stamp() + "-" + slug(asString(item["summary"]))
		path := filepath.Join(".gradient/feedback", id+".json")
		item["$schema"] = "../../schemas/feedback-item.schema.json"
		item["id"] = id
		item["reported_at"] = now()
		if err := writeJSON(path, item); err != nil {
			return err
		}
		if asString(item["route"]) == "backlog" {
			if err := routeFeedback(path, "backlog"); err != nil {
				return err
			}
			fmt.Println("routed feedback to backlog")
		} else {
			fmt.Println(path)
		}
	case "route":
		if len(args) < 3 {
			return errors.New("usage: gradient feedback route <feedback.json> backlog")
		}
		return routeFeedback(args[1], args[2])
	default:
		return fmt.Errorf("unknown feedback command: %s", args[0])
	}
	return nil
}

func parseFeedbackReport(args []string) anymap {
	item := anymap{
		"module":          "Work",
		"classification":  "bug",
		"severity":        "medium",
		"summary":         strings.Join(args, " "),
		"route":           "none",
		"status":          "open",
		"reporter":        "local-operator",
		"scope":           "workspace",
		"profile":         "local",
		"lifecycle_stage": "Feedback",
		"expected":        "Expected behavior was not supplied.",
		"actual":          "Actual behavior was not supplied.",
		"evidence":        []string{},
		"redaction":       "public-safe",
	}
	for i := 0; i < len(args); i++ {
		if !strings.HasPrefix(args[i], "--") || i+1 >= len(args) {
			continue
		}
		key := strings.TrimPrefix(args[i], "--")
		val := args[i+1]
		i++
		switch key {
		case "module", "classification", "severity", "summary", "route", "expected", "actual", "scope", "profile", "owner":
			item[key] = val
		case "evidence":
			item["evidence"] = append(stringSlice(item["evidence"]), val)
		}
	}
	return item
}

func routeFeedback(path, route string) error {
	var f anymap
	if err := readJSON(path, &f); err != nil {
		return err
	}
	f["route"] = route
	if route == "backlog" {
		if err := validateFeedbackRouteInput(f); err != nil {
			return err
		}
		next := nextWorkNumber()
		id := fmt.Sprintf("%03d-%s", next, slug(asString(f["summary"])))
		workPath := filepath.Join("backlog.d", id+".md")
		module := defaultString(asString(f["module"]), "Work")
		if !in(module, "Harness", "Work", "Fleet", "Policy", "Context") {
			return fmt.Errorf("invalid feedback module %q", module)
		}
		fm := anymap{
			"id":              id,
			"title":           asString(f["summary"]),
			"status":          "ready",
			"lifecycle_stage": "Intent",
			"module":          module,
			"labels":          []string{"feedback", asString(f["classification"]), asString(f["severity"])},
			"source": anymap{
				"type": "gradient-feedback",
				"path": path,
			},
			"acceptance": []string{
				"The reported friction is either fixed, documented as a deliberate tradeoff, or split into narrower follow-up work.",
				"The linked feedback item contains enough evidence for a reviewer to understand the disposition.",
			},
			"evidence_required": []string{"gradient work show " + id, "gradient feedback show " + path, "gradient validate"},
		}
		body := "## Source Feedback\n\n" +
			"- feedback: " + path + "\n" +
			"- module: " + module + "\n" +
			"- classification: " + asString(f["classification"]) + "\n" +
			"- severity: " + asString(f["severity"]) + "\n\n" +
			"## Expected\n\n" + asString(f["expected"]) + "\n\n" +
			"## Actual\n\n" + asString(f["actual"]) + "\n\n" +
			"## Evidence\n\n"
		for _, evidence := range stringSlice(f["evidence"]) {
			body += "- " + evidence + "\n"
		}
		body += "\n## Agent Notes\n\nStart by reading the linked feedback JSON. Keep the fix scoped to the reported module and route larger product questions into follow-up work.\n"
		if err := writeDoc(workPath, fm, body); err != nil {
			return err
		}
		f["linked_work_item"] = workPath
	}
	f["status"] = "routed"
	return writeJSON(path, f)
}

func validateFeedbackRouteInput(f anymap) error {
	if asString(f["expected"]) == "" || asString(f["expected"]) == "Expected behavior was not supplied." {
		return errors.New("feedback routed to backlog requires --expected")
	}
	if asString(f["actual"]) == "" || asString(f["actual"]) == "Actual behavior was not supplied." {
		return errors.New("feedback routed to backlog requires --actual")
	}
	if len(stringSlice(f["evidence"])) == 0 {
		return errors.New("feedback routed to backlog requires at least one --evidence")
	}
	if module := defaultString(asString(f["module"]), "Work"); !in(module, "Harness", "Work", "Fleet", "Policy", "Context") {
		return fmt.Errorf("invalid feedback module %q", module)
	}
	return nil
}

func nextWorkNumber() int {
	max := 0
	re := regexp.MustCompile(`^([0-9]{3})-`)
	for _, path := range workPaths(true) {
		if m := re.FindStringSubmatch(filepath.Base(path)); len(m) == 2 {
			var n int
			fmt.Sscanf(m[1], "%d", &n)
			if n > max {
				max = n
			}
		}
	}
	return max + 1
}

func cmdStatus(args []string) error {
	check := len(args) > 0 && args[0] == "--check"
	failures := 0
	configDir := os.Getenv("GRADIENT_CONFIG_DIR")
	if configDir == "" {
		configDir = filepath.Join(os.Getenv("HOME"), ".gradient")
	}
	fmt.Println("Gradient core:", root)
	for label, path := range map[string]string{"config": filepath.Join(configDir, "config.yaml"), "machine brief": filepath.Join(configDir, "AGENTS.md")} {
		if exists(path) {
			fmt.Printf("ok %s: %s\n", label, path)
		} else {
			fmt.Printf("missing %s: %s\n", label, path)
			failures++
		}
	}
	if p, err := exec.LookPath("gradient"); err == nil {
		fmt.Println("ok command:", p)
	} else {
		fmt.Println("missing command: gradient")
		failures++
	}
	fmt.Println("workspace:", root)
	if exists("gradient.yaml") {
		fmt.Println("ok workspace profile: " + filepath.Join(root, "gradient.yaml"))
	}
	if check && failures > 0 {
		return fmt.Errorf("%d status checks failed", failures)
	}
	return nil
}

func cmdInstallGlobal() error {
	configDir := os.Getenv("GRADIENT_CONFIG_DIR")
	if configDir == "" {
		configDir = filepath.Join(os.Getenv("HOME"), ".gradient")
	}
	if err := mustDir(configDir); err != nil {
		return err
	}
	binDir := filepath.Join(os.Getenv("HOME"), ".local", "bin")
	_ = mustDir(binDir)
	link := filepath.Join(binDir, "gradient")
	_ = os.Remove(link)
	if err := os.Symlink(filepath.Join(root, "bin", "gradient"), link); err != nil {
		return err
	}
	if err := writeGlobalConfig(filepath.Join(configDir, "config.yaml")); err != nil {
		return err
	}
	brief := filepath.Join(configDir, "AGENTS.md")
	source := filepath.Join(root, "docs/gradient-machine-brief.md")
	b, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	block := "BEGIN GRADIENT MANAGED BLOCK\nThis block is generated by Gradient. Do not edit inside it manually; change the Gradient source template and regenerate.\n\n" + string(b) + "\nEND GRADIENT MANAGED BLOCK\n"
	return writeManagedBlock(brief, block)
}

func writeGlobalConfig(path string) error {
	config := anymap{}
	if exists(path) {
		if err := readYAML(path, &config); err != nil {
			return err
		}
	}
	if asString(config["default_profile"]) == "" {
		config["default_profile"] = "solo-frontier"
	}
	config["core_root"] = root
	return writeYAML(path, config)
}

func writeManagedBlock(path, block string) error {
	const begin = "BEGIN GRADIENT MANAGED BLOCK"
	const end = "END GRADIENT MANAGED BLOCK"
	existing, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return os.WriteFile(path, []byte(block), 0o644)
		}
		return err
	}
	text := string(existing)
	start := strings.Index(text, begin)
	stop := strings.Index(text, end)
	if start >= 0 && stop >= start {
		if strings.HasPrefix(strings.TrimSpace(text[:start]), "# Gradient Machine Brief") {
			suffix := strings.TrimLeft(text[stop+len(end):], "\n")
			return os.WriteFile(path, []byte(block+suffix), 0o644)
		}
		stop += len(end)
		if stop < len(text) && text[stop] == '\n' {
			stop++
		}
		text = text[:start] + block + text[stop:]
	} else {
		if strings.HasPrefix(strings.TrimSpace(text), "# Gradient Machine Brief") {
			return os.WriteFile(path, []byte(block), 0o644)
		}
		if strings.TrimSpace(text) != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		if strings.TrimSpace(text) != "" {
			text += "\n"
		}
		text += block
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

func cmdConfig() error {
	configDir := os.Getenv("GRADIENT_CONFIG_DIR")
	if configDir == "" {
		configDir = filepath.Join(os.Getenv("HOME"), ".gradient")
	}
	path := filepath.Join(configDir, "config.yaml")
	if !exists(path) {
		if err := cmdInstallGlobal(); err != nil {
			return err
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fmt.Print(string(b))
	return nil
}

func copyFileNew(src, dst string, mode os.FileMode) error {
	if exists(dst) {
		fmt.Println("preserve existing " + dst)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	fmt.Println("create " + dst)
	return err
}

func copyDirNew(src, dst string) error {
	if exists(dst) {
		fmt.Println("preserve existing " + dst)
		return nil
	}
	return copyDirOverwrite(src, dst)
}

func copyDirMergeNew(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relp, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, relp)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if exists(target) {
			fmt.Println("preserve existing " + target)
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			return os.Symlink(link, target)
		}
		info, _ := d.Info()
		return copyFileForce(path, target, info.Mode())
	})
}

func copyDirOverwrite(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relp, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, relp)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if d.Type()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			_ = os.Remove(target)
			return os.Symlink(link, target)
		}
		info, _ := d.Info()
		return copyFileForce(path, target, info.Mode())
	})
}

func copyFileForce(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func appendGitignore(targetRoot string) error {
	path := filepath.Join(targetRoot, ".gitignore")
	block := "\n# Gradient local/private state\n.gradient/private/\n.gradient/sources.local.yaml\n"
	b, _ := os.ReadFile(path)
	if strings.Contains(string(b), ".gradient/sources.local.yaml") {
		return nil
	}
	return os.WriteFile(path, append(b, []byte(block)...), 0o644)
}

func cmdUpgrade(args []string) error {
	apply, target := false, ""
	for _, a := range args {
		if a == "--apply" {
			apply = true
		} else if a == "--dry-run" {
			apply = false
		} else {
			target = a
		}
	}
	if target == "" {
		return errors.New("usage: gradient upgrade [--dry-run|--apply] <repo>")
	}
	out, err := exec.Command("git", "-C", target, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return err
	}
	targetRoot := strings.TrimSpace(string(out))
	files := managedFiles()
	for _, f := range files {
		src, dst := f, filepath.Join(targetRoot, f)
		action := "preserve"
		if !exists(dst) {
			action = "create"
			if apply {
				if err := copyFileForce(src, dst, 0o755); err != nil {
					return err
				}
			}
		} else if sameFile(src, dst) {
			action = "up-to-date"
		} else {
			action = "repo-owned-or-modified"
		}
		fmt.Printf("%s\t%s\n", action, f)
	}
	if apply {
		return writeManagedManifest(root, targetRoot)
	}
	return nil
}

func managedFiles() []string {
	files := []string{"go.mod", "go.sum", "gradient.yaml.example", "bin/gradient"}
	for _, rootDir := range []string{"schemas", "profiles", "standards", "evals", "scripts", "cmd", ".agents/skills", ".agents/agents", ".claude/agents", ".codex/agents", "harness"} {
		filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				files = append(files, path)
			}
			return nil
		})
	}
	sort.Strings(files)
	return files
}

func sameFile(a, b string) bool {
	ia, ea := os.Lstat(a)
	ib, eb := os.Lstat(b)
	if ea == nil && eb == nil && ia.Mode()&os.ModeSymlink != 0 && ib.Mode()&os.ModeSymlink != 0 {
		la, _ := os.Readlink(a)
		lb, _ := os.Readlink(b)
		return la == lb
	}
	ha, ea := fileSHA(a)
	hb, eb := fileSHA(b)
	return ea == nil && eb == nil && ha == hb
}

func fileSHA(path string) (string, error) {
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		link, err := os.Readlink(path)
		if err != nil {
			return "", err
		}
		sum := sha256.Sum256([]byte("symlink:" + link))
		return hex.EncodeToString(sum[:]), nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func writeManagedManifest(source, target string) error {
	var files []anymap
	for _, f := range managedFiles() {
		dst := filepath.Join(target, f)
		if !exists(dst) || !exists(filepath.Join(source, f)) {
			continue
		}
		srcSHA, _ := fileSHA(filepath.Join(source, f))
		dstSHA, _ := fileSHA(dst)
		kind := "file"
		if info, err := os.Lstat(filepath.Join(source, f)); err == nil && info.Mode()&os.ModeSymlink != 0 {
			kind = "symlink"
		}
		files = append(files, anymap{"source_path": f, "target_path": f, "kind": kind, "owner": "gradient-managed", "policy": "update-if-unchanged", "source_sha256": srcSHA, "target_sha256": dstSHA})
	}
	return writeJSON(filepath.Join(target, ".gradient/managed-manifest.json"), anymap{"schema_version": 1, "source_root": source, "source_version": "local-go", "generated_at": now(), "files": files, "repo_owned": []string{"gradient.yaml", "backlog.d", ".gradient/evidence", ".gradient/context", ".gradient/policy", ".gradient/feedback", ".gradient/runs"}})
}
