package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validTasks = `version: 2
updated: 2026-11-24
tasks:
  - id: AEGIS-001
    title: A task
    phase: G0
    status: Proposed
    owner_role: lead
    major_task: false
    approval:
      status: Not requested
    acceptance:
      - Something is true.
    next_action: none
`

func writeFile(t *testing.T, root, name, content string) {
	t.Helper()

	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create dir for %s: %v", name, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func repositoriesFixture(visibility string) string {
	var b strings.Builder
	b.WriteString("repositories:\n")
	for _, name := range approvedRepositories {
		fmt.Fprintf(&b, "  - name: %s\n    owner: zenops-labs\n    visibility: %s\n", name, visibility)
	}
	return b.String()
}

// newRepo builds the smallest tree the checks accept, so each test only has to
// break one thing.
func newRepo(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	writeFile(t, root, "coordination/tasks.yaml", validTasks)
	writeFile(t, root, "coordination/repositories.yaml", repositoriesFixture("private"))
	writeFile(t, root, "coordination/task-schema.json", "{}")
	writeFile(t, root, "skills-lock.json", "{}")

	return root
}

func TestValidTreePassesEveryCheck(t *testing.T) {
	root := newRepo(t)

	for _, c := range allChecks() {
		if err := c.fn(root); err != nil {
			t.Errorf("%s failed on a valid tree: %v", c.name, err)
		}
	}
}

func TestDoneWithoutEvidenceIsRejected(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "coordination/tasks.yaml", strings.Replace(
		validTasks, "status: Proposed", "status: Done", 1))

	if err := checkTasks(root); err == nil {
		t.Fatal("expected a failure for a Done task with no evidence")
	} else if !strings.Contains(err.Error(), "Done without evidence") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMajorTaskCannotStartUnapproved(t *testing.T) {
	root := newRepo(t)
	changed := strings.NewReplacer(
		"status: Proposed", "status: In progress",
		"major_task: false", "major_task: true",
	).Replace(validTasks)
	writeFile(t, root, "coordination/tasks.yaml", changed)

	err := checkTasks(root)
	if err == nil {
		t.Fatal("expected a failure for an unapproved major task")
	}
	// The old Ruby script wrote %w[Ready "In progress"], which silently became
	// ["Ready", "\"In progress\""] and never matched. This asserts the fix.
	if !strings.Contains(err.Error(), `is "In progress" but not approved`) {
		t.Fatalf("the In progress gate did not fire: %v", err)
	}
}

func TestUnquotedColonInAcceptanceIsRejected(t *testing.T) {
	root := newRepo(t)
	// A colon followed by a space turns a list item into a mapping. Ruby's
	// Psych accepted it and the criteria silently stopped being strings.
	writeFile(t, root, "coordination/tasks.yaml", strings.Replace(
		validTasks, "      - Something is true.", "      - If Free: do the thing.", 1))

	if err := checkTasks(root); err == nil {
		t.Fatal("expected a decode failure for an unquoted colon in a list item")
	}
}

func TestDependencyCycleIsReported(t *testing.T) {
	root := newRepo(t)
	cyclic := `version: 2
tasks:
  - id: AEGIS-001
    title: One
    phase: G0
    status: Proposed
    owner_role: lead
    major_task: false
    approval: {status: Not requested}
    acceptance: [a]
    next_action: none
    dependencies: [AEGIS-002]
  - id: AEGIS-002
    title: Two
    phase: G0
    status: Proposed
    owner_role: lead
    major_task: false
    approval: {status: Not requested}
    acceptance: [b]
    next_action: none
    dependencies: [AEGIS-001]
`
	writeFile(t, root, "coordination/tasks.yaml", cyclic)

	err := checkTasks(root)
	if err == nil {
		t.Fatal("expected a dependency cycle to be reported")
	}
	if !strings.Contains(err.Error(), "dependency cycle") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUnknownDependencyIsReported(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "coordination/tasks.yaml", strings.Replace(
		validTasks, "next_action: none", "dependencies: [AEGIS-999]\n    next_action: none", 1))

	err := checkTasks(root)
	if err == nil || !strings.Contains(err.Error(), "unknown task AEGIS-999") {
		t.Fatalf("expected an unknown dependency failure, got %v", err)
	}
}

func TestRepositoryVisibilityIsEnforced(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "coordination/repositories.yaml", repositoriesFixture("public"))

	err := checkRepositories(root)
	if err == nil || !strings.Contains(err.Error(), "not private") {
		t.Fatalf("expected a visibility failure, got %v", err)
	}
}

func TestBrokenLinkIsReported(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "README.md", "See [the design](docs/NOPE.md).\n")

	err := checkLinks(root)
	if err == nil || !strings.Contains(err.Error(), "docs/NOPE.md") {
		t.Fatalf("expected a broken link failure, got %v", err)
	}
}

func TestAnchorAndExternalLinksAreIgnored(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "README.md", "See [here](#a-heading) and [there](https://example.com/x).\n")

	if err := checkLinks(root); err != nil {
		t.Fatalf("anchor and external links must not be resolved: %v", err)
	}
}

func TestRelativeLinkToSiblingDirectoryResolves(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "docs/adr/0001-decision.md", "# Decision\n")
	writeFile(t, root, "docs/README.md", "See [ADR-0001](adr/0001-decision.md#context).\n")

	if err := checkLinks(root); err != nil {
		t.Fatalf("a valid relative link with a fragment must resolve: %v", err)
	}
}

func TestForbiddenArtefactsAreReported(t *testing.T) {
	root := newRepo(t)
	writeFile(t, root, "infra/terraform.tfstate", "{}")
	writeFile(t, root, ".env", "SECRET=1\n")
	writeFile(t, root, "secrets/credentials", "x\n")

	err := checkForbidden(root)
	if err == nil {
		t.Fatal("expected forbidden artefacts to be reported")
	}
	for _, want := range []string{"terraform.tfstate", ".env", "credentials"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("expected %s in the failure, got %v", want, err)
		}
	}
}

func TestResolveLinkIgnoresTitlesAndEscapes(t *testing.T) {
	root := t.TempDir()

	cases := []struct {
		target   string
		want     string
		external bool
	}{
		{"docs/a.md", filepath.Join(root, "docs", "a.md"), false},
		{"docs/a.md#section", filepath.Join(root, "docs", "a.md"), false},
		{`docs/a.md "Title"`, filepath.Join(root, "docs", "a.md"), false},
		{"<docs/a.md>", filepath.Join(root, "docs", "a.md"), false},
		{"/docs/a.md", filepath.Join(root, "docs", "a.md"), false},
		{"#anchor", "", true},
	}

	for _, c := range cases {
		got, external := resolveLink(root, root, c.target)
		if got != c.want || external != c.external {
			t.Errorf("resolveLink(%q) = (%q, %v), want (%q, %v)", c.target, got, external, c.want, c.external)
		}
	}
}
