// Command validate checks the structural invariants of the aegis-project
// control repository: the task registry, the repository map, JSON documents,
// relative markdown links and forbidden artefacts.
//
// It replaces a Ruby script (D-109). The reason is not taste: macOS ships Ruby
// 2.6, end-of-life since 2021, and a security-relevant check must not depend on
// an unpatched interpreter. A compiled binary has no interpreter version to
// drift and no install step, so the tool that gates a commit runs the same way
// on the owner's Mac, a Windows laptop and a CI runner.
//
// Checks structure and consistency, not prose quality.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	tasksPath        = "coordination/tasks.yaml"
	repositoriesPath = "coordination/repositories.yaml"
)

var (
	statuses = []string{
		"Proposed", "Awaiting approval", "Ready", "In progress", "In review",
		"Fix required", "Blocked", "Verified", "Done", "Deferred",
	}

	approvalStatuses = []string{
		"Not requested", "Awaiting approval", "Approved", "Rejected", "Revoked", "Superseded",
	}

	phases = []string{"G0", "G1", "G2", "G3", "G4", "G5"}

	approvedRepositories = []string{
		"aegis-project", "aegis-api", "aegis-shipment", "aegis-infrastructure", "aegis-gitops",
	}

	// A status of Ready or In progress is a claim that work may start, so a
	// major task in either state must already be approved.
	startableStatuses = []string{"Ready", "In progress"}

	jsonFiles = []string{"coordination/task-schema.json", "skills-lock.json"}

	taskIDPattern = regexp.MustCompile(`^AEGIS-\d{3}[a-z]?$`)
	linkPattern   = regexp.MustCompile(`\[[^\]]*\]\(([^)]+)\)`)

	forbiddenPathPatterns = []*regexp.Regexp{
		regexp.MustCompile(`\.tfstate$`),
		regexp.MustCompile(`\.tfstate\.backup$`),
		regexp.MustCompile(`\.tfplan$`),
		regexp.MustCompile(`\.auto\.tfvars$`),
		regexp.MustCompile(`(^|/)\.env$`),
		regexp.MustCompile(`credentials$`),
		regexp.MustCompile(`\.pem$`),
		regexp.MustCompile(`kubeconfig$`),
		regexp.MustCompile(`\.p12$`),
	}

	// Vendor and build output are third-party or generated; scanning them for
	// links would produce noise that hides a real broken link.
	skipDirs = map[string]bool{
		".git": true, "node_modules": true, "vendor": true, "bin": true,
	}
)

type task struct {
	ID           string   `yaml:"id"`
	Title        string   `yaml:"title"`
	Phase        string   `yaml:"phase"`
	Status       string   `yaml:"status"`
	OwnerRole    string   `yaml:"owner_role"`
	MajorTask    bool     `yaml:"major_task"`
	Approval     approval `yaml:"approval"`
	Acceptance   []string `yaml:"acceptance"`
	NextAction   string   `yaml:"next_action"`
	Dependencies []string `yaml:"dependencies"`
	Repositories []string `yaml:"repositories"`
	Evidence     []string `yaml:"evidence"`
	RetryCount   *int     `yaml:"retry_count"`
}

type approval struct {
	Status    string `yaml:"status"`
	Date      string `yaml:"date"`
	Reference string `yaml:"reference"`
	Scope     string `yaml:"scope"`
}

// problems accumulates every failure in one check so the operator fixes them in
// one pass instead of one run per mistake.
type problems []string

func (p *problems) addf(format string, args ...any) {
	*p = append(*p, fmt.Sprintf(format, args...))
}

func (p problems) err() error {
	if len(p) == 0 {
		return nil
	}
	return errors.New(strings.Join(p, "\n  "))
}

type check struct {
	name string
	fn   func(root string) error
}

func allChecks() []check {
	return []check{
		{"tasks.yaml parses and conforms", checkTasks},
		{"repositories.yaml matches the approved set", checkRepositories},
		{"JSON files parse", checkJSON},
		{"relative markdown links resolve", checkLinks},
		{"no obvious secret or state artefacts tracked", checkForbidden},
	}
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		if !errors.Is(err, errValidationFailed) {
			fmt.Fprintf(os.Stderr, "%v\n", err)
		}
		os.Exit(1)
	}
}

var errValidationFailed = errors.New("validation failed")

func run(args []string) error {
	command := "all"
	if len(args) > 0 {
		command = args[0]
	}

	root, err := findRoot()
	if err != nil {
		return err
	}

	switch command {
	case "all":
		return runAll(root)
	case "tasks":
		return runOne(root, check{"tasks.yaml parses and conforms", checkTasks})
	case "links":
		return runOne(root, check{"relative markdown links resolve", checkLinks})
	case "yaml":
		return runYAML(root)
	case "status":
		return runStatus(root)
	default:
		return fmt.Errorf("unknown command %q: expected all, tasks, links, yaml or status", command)
	}
}

// findRoot walks up from the working directory so the tool can be invoked from
// the repository root or from tools/validate without a path flag.
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, statErr := os.Stat(filepath.Join(dir, tasksPath)); statErr == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not find the repository root: no %s above the working directory", tasksPath)
		}
		dir = parent
	}
}

func runAll(root string) error {
	checks := allChecks()

	type result struct {
		name string
		err  error
	}

	results := make([]result, 0, len(checks))
	for _, c := range checks {
		results = append(results, result{c.name, c.fn(root)})
	}

	fmt.Printf("checks run: %d\n", len(checks))

	var failures problems
	for _, r := range results {
		if r.err != nil {
			fmt.Printf("  FAIL %s\n", r.name)
			failures.addf("%s: %v", r.name, r.err)
			continue
		}
		fmt.Printf("  ok  %s\n", r.name)
	}

	if err := failures.err(); err != nil {
		fmt.Fprintf(os.Stderr, "\nvalidation failed:\n  FAIL %v\n", err)
		return errValidationFailed
	}

	fmt.Println("validation passed")
	return nil
}

// runOne is the single-check path, used by the narrow make targets.
func runOne(root string, c check) error {
	if err := c.fn(root); err != nil {
		return fmt.Errorf("%s: %w", c.name, err)
	}

	fmt.Printf("  ok  %s\n", c.name)
	return nil
}

func checkTasks(root string) error {
	doc, err := loadYAML(filepath.Join(root, tasksPath))
	if err != nil {
		return err
	}

	if doc.Kind != yaml.MappingNode {
		return errors.New("root must be a mapping")
	}

	tasksNode := mappingValue(doc, "tasks")
	if tasksNode == nil || tasksNode.Kind != yaml.SequenceNode {
		return errors.New(`"tasks" must be a list`)
	}

	var problems problems
	seen := make(map[string]bool)
	ids := make(map[string]bool)
	parsed := make([]task, 0, len(tasksNode.Content))

	for _, node := range tasksNode.Content {
		keys := keySet(node)

		var t task
		if err := node.Decode(&t); err != nil {
			problems.addf("task %d does not decode: %v", len(parsed)+1, err)
			continue
		}

		label := t.ID
		if label == "" {
			label = fmt.Sprintf("task %d", len(parsed)+1)
		}

		for _, required := range []string{
			"id", "title", "phase", "status", "owner_role", "major_task",
			"approval", "acceptance", "next_action",
		} {
			if _, ok := keys[required]; !ok {
				problems.addf("%s missing required key %s", label, required)
			}
		}

		if majorNode, ok := keys["major_task"]; ok && majorNode.Tag != "!!bool" {
			problems.addf("%s major_task must be boolean", label)
		}

		if !taskIDPattern.MatchString(t.ID) {
			problems.addf("bad id %q", t.ID)
		}
		if seen[t.ID] {
			problems.addf("duplicate task id %s", t.ID)
		}
		seen[t.ID] = true
		ids[t.ID] = true

		if !contains(phases, t.Phase) {
			problems.addf("%s bad phase %q", label, t.Phase)
		}
		if !contains(statuses, t.Status) {
			problems.addf("%s bad status %q", label, t.Status)
		}
		if len(t.Acceptance) == 0 {
			problems.addf("%s needs acceptance criteria", label)
		}
		if !contains(approvalStatuses, t.Approval.Status) {
			problems.addf("%s bad approval status %q", label, t.Approval.Status)
		}
		if t.Approval.Status == "Approved" || t.Approval.Status == "Rejected" {
			if t.Approval.Date == "" {
				problems.addf("%s approved/rejected without a date", label)
			}
			if t.Approval.Reference == "" {
				problems.addf("%s approved/rejected without a reference", label)
			}
		}
		if t.MajorTask && contains(startableStatuses, t.Status) && t.Approval.Status != "Approved" {
			problems.addf("%s is %q but not approved", label, t.Status)
		}
		if t.RetryCount != nil && *t.RetryCount > 2 {
			problems.addf("%s retry_count above the two-attempt limit", label)
		}
		if t.Status == "Done" && len(t.Evidence) == 0 {
			problems.addf("%s is Done without evidence", label)
		}

		for _, repository := range t.Repositories {
			if !contains(approvedRepositories, repository) {
				problems.addf("%s unknown repository %s", label, repository)
			}
		}

		parsed = append(parsed, t)
	}

	// Dependencies are checked after the first pass because a task may point at
	// one that appears later in the file.
	for _, t := range parsed {
		for _, dependency := range t.Dependencies {
			if !ids[dependency] {
				problems.addf("%s depends on unknown task %s", t.ID, dependency)
			}
		}
	}

	for _, cycle := range dependencyCycles(parsed) {
		problems.addf("dependency cycle: %s", strings.Join(cycle, " -> "))
	}

	return problems.err()
}

// dependencyCycles is a depth-first search over the dependency edges. A cycle
// means no task in the loop can ever become Ready, which is worth catching
// while the registry is small.
func dependencyCycles(tasks []task) [][]string {
	edges := make(map[string][]string, len(tasks))
	for _, t := range tasks {
		edges[t.ID] = t.Dependencies
	}

	const (
		unvisited = 0
		active    = 1
		complete  = 2
	)

	state := make(map[string]int, len(tasks))
	var stack []string
	var cycles [][]string

	var visit func(id string) bool
	visit = func(id string) bool {
		switch state[id] {
		case active:
			cycle := append([]string{}, stack...)
			cycles = append(cycles, append(cycle, id))
			return true
		case complete:
			return false
		}

		state[id] = active
		stack = append(stack, id)

		for _, next := range edges[id] {
			if _, known := edges[next]; !known {
				continue // reported separately as an unknown dependency
			}
			visit(next)
		}

		stack = stack[:len(stack)-1]
		state[id] = complete
		return false
	}

	ids := make([]string, 0, len(tasks))
	for id := range edges {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	for _, id := range ids {
		visit(id)
	}

	return cycles
}

func checkRepositories(root string) error {
	doc, err := loadYAML(filepath.Join(root, repositoriesPath))
	if err != nil {
		return err
	}

	if doc.Kind != yaml.MappingNode {
		return errors.New("root must be a mapping")
	}

	nodes := mappingValue(doc, "repositories")
	if nodes == nil || nodes.Kind != yaml.SequenceNode {
		return errors.New(`"repositories" must be a list`)
	}

	var problems problems
	var names []string

	for _, node := range nodes.Content {
		var entry struct {
			Name       string `yaml:"name"`
			Owner      string `yaml:"owner"`
			Visibility string `yaml:"visibility"`
		}
		if err := node.Decode(&entry); err != nil {
			problems.addf("repository entry does not decode: %v", err)
			continue
		}

		names = append(names, entry.Name)

		if entry.Visibility != "private" {
			problems.addf("%s is not private (visibility %q)", entry.Name, entry.Visibility)
		}
		if entry.Owner != "zenops-labs" {
			problems.addf("%s owner is not zenops-labs (owner %q)", entry.Name, entry.Owner)
		}
	}

	sort.Strings(names)
	expected := append([]string{}, approvedRepositories...)
	sort.Strings(expected)

	if strings.Join(names, ",") != strings.Join(expected, ",") {
		problems.addf("repository set %v does not match the approved five %v", names, expected)
	}

	return problems.err()
}

func checkJSON(root string) error {
	var problems problems

	for _, name := range jsonFiles {
		path := filepath.Join(root, name)

		raw, err := os.ReadFile(path)
		if err != nil {
			problems.addf("%s: %v", name, err)
			continue
		}

		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			problems.addf("%s: %v", name, err)
		}
	}

	return problems.err()
}

func checkLinks(root string) error {
	var problems problems

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if skipDirs[entry.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".md" {
			return nil
		}

		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		for _, match := range linkPattern.FindAllStringSubmatch(string(raw), -1) {
			target := match[1]
			if skipLink(target) {
				continue
			}

			resolved, external := resolveLink(root, filepath.Dir(path), target)
			if external {
				continue
			}

			if _, statErr := os.Stat(resolved); statErr != nil {
				problems.addf("%s -> %s", relative, target)
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	if err := problems.err(); err != nil {
		return fmt.Errorf("broken links:\n  %w", err)
	}
	return nil
}

func skipLink(target string) bool {
	trimmed := strings.TrimSpace(target)
	for _, prefix := range []string{"http://", "https://", "mailto:", "#"} {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}
	return trimmed == ""
}

// resolveLink returns the path a relative link points at. The bool reports a
// link the checker deliberately does not follow: a bare anchor, or a path that
// escapes the repository.
func resolveLink(root, dir, target string) (string, bool) {
	path := strings.TrimSpace(target)
	path = strings.TrimPrefix(path, "<")
	path = strings.TrimSuffix(path, ">")

	// Drop a markdown title: [text](path "title").
	if idx := strings.IndexByte(path, ' '); idx >= 0 {
		path = path[:idx]
	}

	// Drop the fragment before resolving; a missing anchor is not a missing file.
	if idx := strings.IndexByte(path, '#'); idx >= 0 {
		path = path[:idx]
	}
	if path == "" {
		return "", true
	}

	if strings.HasPrefix(path, "/") {
		return filepath.Join(root, filepath.FromSlash(path)), false
	}

	return filepath.Clean(filepath.Join(dir, filepath.FromSlash(path))), false
}

func checkForbidden(root string) error {
	var problems problems

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}

		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		slashed := filepath.ToSlash(relative)

		for _, pattern := range forbiddenPathPatterns {
			if pattern.MatchString(slashed) {
				problems.addf("%s", slashed)
				break
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	if err := problems.err(); err != nil {
		return fmt.Errorf("forbidden files present: %w", err)
	}
	return nil
}

// runYAML parses every YAML file so a syntax error anywhere is caught, not only
// in the two files the task checks read.
func runYAML(root string) error {
	var problems problems
	var files int

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if skipDirs[entry.Name()] {
				return filepath.SkipDir
			}
			return nil
		}

		switch filepath.Ext(path) {
		case ".yaml", ".yml":
		default:
			return nil
		}

		files++

		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		var decoded any
		if err := yaml.Unmarshal(raw, &decoded); err != nil {
			relative, relErr := filepath.Rel(root, path)
			if relErr != nil {
				relative = path
			}
			problems.addf("%s: %v", relative, err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	if err := problems.err(); err != nil {
		return fmt.Errorf("yaml parse failure:\n  %w", err)
	}

	fmt.Printf("yaml ok (%d files)\n", files)
	return nil
}

func runStatus(root string) error {
	doc, err := loadYAML(filepath.Join(root, tasksPath))
	if err != nil {
		return err
	}

	tasksNode := mappingValue(doc, "tasks")
	if tasksNode == nil || tasksNode.Kind != yaml.SequenceNode {
		return errors.New(`"tasks" must be a list`)
	}

	counts := make(map[string]int, len(statuses))
	total := 0

	for _, node := range tasksNode.Content {
		var t task
		if err := node.Decode(&t); err != nil {
			return err
		}
		counts[t.Status]++
		total++
	}

	names := make([]string, 0, len(counts))
	for name := range counts {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		fmt.Printf("%-18s %d\n", name, counts[name])
	}
	fmt.Printf("%-18s %d\n", "total", total)

	return nil
}

func loadYAML(path string) (*yaml.Node, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if doc.Kind == 0 {
		return nil, fmt.Errorf("%s is empty", path)
	}

	return doc.Content[0], nil
}

// mappingValue returns the value node for a key in a YAML mapping, or nil.
func mappingValue(node *yaml.Node, key string) *yaml.Node {
	if node.Kind != yaml.MappingNode {
		return nil
	}

	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}

	return nil
}

func keySet(node *yaml.Node) map[string]*yaml.Node {
	keys := make(map[string]*yaml.Node)
	if node.Kind != yaml.MappingNode {
		return keys
	}

	for i := 0; i+1 < len(node.Content); i += 2 {
		keys[node.Content[i].Value] = node.Content[i+1]
	}

	return keys
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
