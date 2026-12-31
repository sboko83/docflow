package cycle

import (
	"encoding/json"
	"errors"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"bsv-docflow/internal/clierrors"
	"bsv-docflow/internal/format"
)

const commitPlanPath = "docs/plans/P001-plan.md"

func commitPlan(status string) string {
	return cyclePlan("P001", "active", cycleUnit("P001.1.1", status))
}

func makeCommitProject(t *testing.T, plan string, files map[string]string) string {
	t.Helper()
	return makeCycleProject(t, cycleDocflow("P001"), map[string]string{"P001": plan}, files)
}

func startCommitUnit(t *testing.T, root string) {
	t.Helper()
	result, err := Prompt(root, "P001.1.1", nil)
	if err != nil || result.Code != 0 {
		t.Fatalf("Prompt() = %#v, %v", result, err)
	}
}

func verifyAndDoneCommitUnit(t *testing.T, root string, repos func(string) ([]string, error)) {
	t.Helper()
	if result, err := Verify(root, "P001.1.1", nil, false, repos, nil); err != nil || result.Code != 0 {
		t.Fatalf("Verify() = %#v, %v", result, err)
	}
	if result, err := Done(root, "P001.1.1", []string{"первое", "второе"}, []string{"д"}, repos); err != nil || result.Code != 0 {
		t.Fatalf("Done() = %#v, %v", result, err)
	}
}

func TestCommitMessage(t *testing.T) {
	text := strings.Replace(commitPlan("x"), "Commit: P001.1.1: unit\n", "Commit: P001.1.1: unit\nHandoff:\n- первое\n- второе\n", 1)
	plan, err := format.ParsePlan(text, commitPlanPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := CommitMessage(plan.Unit("P001.1.1")); got != "P001.1.1: unit\n\n- первое\n- второе\n" {
		t.Fatalf("CommitMessage() = %q", got)
	}
	plan, err = format.ParsePlan(commitPlan("x"), commitPlanPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := CommitMessage(plan.Unit("P001.1.1")); got != "P001.1.1: unit\n" {
		t.Fatalf("CommitMessage() without Handoff = %q", got)
	}
}

func TestCommitFullCycle(t *testing.T) {
	root := makeCommitProject(t, commitPlan(" "), map[string]string{"a.py": "print(1)\n"})
	startCommitUnit(t, root)
	writeCycleFile(t, root, "a.py", "print(2)\n")
	writeCycleFile(t, root, "src/new.py", "x = 1\n")
	verifyAndDoneCommitUnit(t, root, nil)

	result, err := Commit(root, "P001.1.1", nil)
	if err != nil || result.Code != 0 {
		t.Fatalf("Commit() = %#v, %v", result, err)
	}
	lines := strings.Split(strings.TrimSuffix(result.Stdout, "\n"), "\n")
	if !strings.HasSuffix(lines[0], " P001.1.1: unit") {
		t.Fatalf("commit output = %q", result.Stdout)
	}
	sort.Strings(lines[1:])
	wantFiles := []string{commitPlanPath, "a.py", "src/new.py"}
	sort.Strings(wantFiles)
	if strings.Join(lines[1:], "\n") != strings.Join(wantFiles, "\n") {
		t.Fatalf("committed files = %q, want %q", lines[1:], wantFiles)
	}
	if got := gitCycle(t, root, "log", "-1", "--format=%B"); got != "P001.1.1: unit\n\n- первое\n- второе\n\n" {
		t.Fatalf("commit message = %q", got)
	}
	if got := gitCycle(t, root, "status", "--porcelain"); got != "" {
		t.Fatalf("worktree after commit = %q", got)
	}
	if _, found, err := savedFingerprint(root, "P001.1.1"); err != nil || found {
		t.Fatalf("saved fingerprint remains: found=%v err=%v", found, err)
	}
	plan, unit, err := findUnit(root, "P001.1.1")
	if err != nil || plan == nil || unit.Status != "x" {
		t.Fatalf("committed unit = %#v, %v", unit, err)
	}
}

func TestCommitRejectsWrongStatusAndChangedTree(t *testing.T) {
	t.Run("not done", func(t *testing.T) {
		root := makeCommitProject(t, commitPlan(" "), map[string]string{"a.py": "print(1)\n"})
		startCommitUnit(t, root)
		if result, err := Verify(root, "P001.1.1", nil, false, nil, nil); err != nil || result.Code != 0 {
			t.Fatalf("Verify() = %#v, %v", result, err)
		}
		result, err := Commit(root, "P001.1.1", nil)
		if err != nil || result.Code != 5 || !strings.Contains(result.Stderr, "expected [x]") {
			t.Fatalf("Commit() = %#v, %v", result, err)
		}
	})

	t.Run("tree changed after done", func(t *testing.T) {
		root := makeCommitProject(t, commitPlan(" "), map[string]string{"a.py": "print(1)\n"})
		startCommitUnit(t, root)
		writeCycleFile(t, root, "a.py", "print(2)\n")
		verifyAndDoneCommitUnit(t, root, nil)
		writeCycleFile(t, root, "a.py", "print(3)\n")
		result, err := Commit(root, "P001.1.1", nil)
		if err != nil || result.Code != 5 || !strings.Contains(result.Stderr, "tree changed after verify") {
			t.Fatalf("Commit() = %#v, %v", result, err)
		}
		if got := gitCycle(t, root, "log", "--format=%s"); got != "initial\n" {
			t.Fatalf("unexpected commit after changed tree: %q", got)
		}
	})

	t.Run("already committed", func(t *testing.T) {
		root := makeCommitProject(t, commitPlan(" "), map[string]string{"a.py": "print(1)\n"})
		startCommitUnit(t, root)
		verifyAndDoneCommitUnit(t, root, nil)
		if result, err := Commit(root, "P001.1.1", nil); err != nil || result.Code != 0 {
			t.Fatalf("first Commit() = %#v, %v", result, err)
		}
		result, err := Commit(root, "P001.1.1", nil)
		if err != nil || result.Code != 5 {
			t.Fatalf("second Commit() = %#v, %v", result, err)
		}
	})
}

func TestFinish(t *testing.T) {
	t.Run("full cycle", func(t *testing.T) {
		root := makeCommitProject(t, commitPlan(" "), map[string]string{"a.py": "print(1)\n"})
		startCommitUnit(t, root)
		writeCycleFile(t, root, "a.py", "print(2)\n")
		result, err := Finish(root, "P001.1.1", []string{"первое"}, []string{"д"}, nil, nil, nil)
		if err != nil || result.Code != 0 {
			t.Fatalf("Finish() = %#v, %v", result, err)
		}
		lines := strings.Split(strings.TrimSuffix(result.Stdout, "\n"), "\n")
		if len(lines) != 5 || lines[0] != "P001.1.1: verify passed: true" || lines[1] != "P001.1.1: done" || !strings.HasSuffix(lines[2], " P001.1.1: unit") {
			t.Fatalf("Finish() output = %q", result.Stdout)
		}
		sort.Strings(lines[3:])
		if strings.Join(lines[3:], "\n") != "a.py\ndocs/plans/P001-plan.md" {
			t.Fatalf("Finish() file output = %q", lines[3:])
		}
		if got := gitCycle(t, root, "status", "--porcelain"); got != "" {
			t.Fatalf("worktree after Finish() = %q", got)
		}
	})

	t.Run("verify failure", func(t *testing.T) {
		plan := strings.Replace(commitPlan(" "), "Verify: `true`", "Verify: `false`", 1)
		root := makeCommitProject(t, plan, map[string]string{"a.py": "print(1)\n"})
		startCommitUnit(t, root)
		writeCycleFile(t, root, "a.py", "print(2)\n")
		result, err := Finish(root, "P001.1.1", []string{"h"}, nil, nil, nil, nil)
		if err != nil || result.Code != 4 || !strings.Contains(result.Stdout, "verify failed") {
			t.Fatalf("Finish() = %#v, %v", result, err)
		}
		_, unit, err := findUnit(root, "P001.1.1")
		if err != nil || unit.Status != "~" || gitCycle(t, root, "log", "--format=%s") != "initial\n" {
			t.Fatalf("failed finish changed cycle state: unit=%#v err=%v", unit, err)
		}
	})

	t.Run("skip verify", func(t *testing.T) {
		root := makeCommitProject(t, commitPlan(" "), map[string]string{"a.py": "print(1)\n"})
		startCommitUnit(t, root)
		writeCycleFile(t, root, "a.py", "print(2)\n")
		reason := "нет сети"
		result, err := Finish(root, "P001.1.1", []string{"h"}, nil, &reason, nil, nil)
		if err != nil || result.Code != 0 || !strings.Contains(result.Stdout, "verify skipped: нет сети") {
			t.Fatalf("Finish() with skip = %#v, %v", result, err)
		}
		if !strings.Contains(gitCycle(t, root, "log", "-1", "--format=%B"), "Verify skipped: нет сети") {
			t.Fatal("skip reason was not added to the commit message")
		}
	})

	t.Run("without prompt", func(t *testing.T) {
		root := makeCommitProject(t, commitPlan(" "), map[string]string{"a.py": "print(1)\n"})
		result, err := Finish(root, "P001.1.1", []string{"h"}, nil, nil, nil, nil)
		if err != nil || result.Code != 5 || !strings.Contains(result.Stdout, "verify passed") || !strings.Contains(result.Stderr, "expected [~]") {
			t.Fatalf("Finish() without prompt = %#v, %v", result, err)
		}
	})
}

func finishVerifyPlan(verify, gate string) string {
	plan := strings.Replace(commitPlan(" "), "Verify: `true`", "Verify: `"+verify+"`", 1)
	if gate != "" {
		plan = strings.Replace(plan, "status: active\n", "status: active\ngate: "+gate+"\n", 1)
	}
	return plan
}

func verifyMarkerLines(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(data))
}

func startFinishMarkerUnit(t *testing.T, gate bool) (root, marker string) {
	t.Helper()
	marker = filepath.ToSlash(filepath.Join(t.TempDir(), "verify-runs.log"))
	t.Setenv("DOCFLOW_TEST_VERIFY_LOG", marker)
	verifyCommand := `echo verify >> "$DOCFLOW_TEST_VERIFY_LOG"`
	gateCommand := ""
	if gate {
		gateCommand = `echo gate >> "$DOCFLOW_TEST_VERIFY_LOG"`
	}
	root = makeCommitProject(t, finishVerifyPlan(verifyCommand, gateCommand), map[string]string{"a.py": "print(1)\n"})
	startCommitUnit(t, root)
	writeCycleFile(t, root, "a.py", "print(2)\n")
	return root, marker
}

func TestFinishReusesVerify(t *testing.T) {
	t.Run("unchanged tree", func(t *testing.T) {
		root, marker := startFinishMarkerUnit(t, true)
		if result, err := Verify(root, "P001.1.1", nil, false, nil, nil); err != nil || result.Code != 0 {
			t.Fatalf("Verify() = %#v, %v", result, err)
		}
		result, err := Finish(root, "P001.1.1", []string{"h"}, nil, nil, nil, nil)
		if err != nil || result.Code != 0 {
			t.Fatalf("Finish() = %#v, %v", result, err)
		}
		lines := strings.Split(strings.TrimSuffix(result.Stdout, "\n"), "\n")
		if len(lines) < 3 || lines[0] != "P001.1.1: verify reused (tree unchanged since the last verify)" || lines[1] != "P001.1.1: done" {
			t.Fatalf("Finish() output = %q", result.Stdout)
		}
		if got := strings.Join(verifyMarkerLines(t, marker), ","); got != "verify,gate" {
			t.Fatalf("verify ran again on an unchanged tree: %q", got)
		}
		if got := gitCycle(t, root, "status", "--porcelain"); got != "" {
			t.Fatalf("worktree after Finish() = %q", got)
		}
	})

	t.Run("changed tree re-runs", func(t *testing.T) {
		root, marker := startFinishMarkerUnit(t, true)
		if result, err := Verify(root, "P001.1.1", nil, false, nil, nil); err != nil || result.Code != 0 {
			t.Fatalf("Verify() = %#v, %v", result, err)
		}
		writeCycleFile(t, root, "a.py", "print(3)\n")
		result, err := Finish(root, "P001.1.1", []string{"h"}, nil, nil, nil, nil)
		if err != nil || result.Code != 0 {
			t.Fatalf("Finish() = %#v, %v", result, err)
		}
		if !strings.Contains(result.Stdout, "P001.1.1: verify passed:") || strings.Contains(result.Stdout, "verify reused") {
			t.Fatalf("Finish() did not re-run verify on a changed tree: %q", result.Stdout)
		}
		if got := strings.Join(verifyMarkerLines(t, marker), ","); got != "verify,gate,verify,gate" {
			t.Fatalf("verify marker = %q, want a second full run", got)
		}
		if got := gitCycle(t, root, "show", "HEAD:a.py"); got != "print(3)\n" {
			t.Fatalf("committed a.py = %q", got)
		}
	})

	t.Run("failed verify is not reused", func(t *testing.T) {
		root := makeCommitProject(t, finishVerifyPlan("test -f ok.txt", ""), map[string]string{"a.py": "print(1)\n", "ok.txt": ""})
		startCommitUnit(t, root)
		writeCycleFile(t, root, "a.py", "print(2)\n")
		if result, err := Verify(root, "P001.1.1", nil, false, nil, nil); err != nil || result.Code != 0 {
			t.Fatalf("Verify() = %#v, %v", result, err)
		}
		plan, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(commitPlanPath)))
		if err != nil {
			t.Fatal(err)
		}
		writeCycleFile(t, root, commitPlanPath, strings.Replace(string(plan), "Verify: `test -f ok.txt`", "Verify: `false`", 1))
		if result, err := Verify(root, "P001.1.1", nil, false, nil, nil); err != nil || result.Code != 4 {
			t.Fatalf("Verify(false) = %#v, %v", result, err)
		}
		if saved, found, err := savedFingerprint(root, "P001.1.1"); err != nil || found || saved != "" {
			t.Fatalf("saved fingerprint after failure = %q, %v, %v", saved, found, err)
		}
		result, err := Finish(root, "P001.1.1", []string{"h"}, nil, nil, nil, nil)
		if err != nil || result.Code != 4 || !strings.Contains(result.Stdout, "verify failed") || strings.Contains(result.Stdout, "verify reused") {
			t.Fatalf("Finish() after failed verify = %#v, %v", result, err)
		}
		if got := gitCycle(t, root, "log", "--format=%s"); got != "initial\n" {
			t.Fatalf("unexpected commit after failed verify: %q", got)
		}
	})

	t.Run("skip record is not reused", func(t *testing.T) {
		root, marker := startFinishMarkerUnit(t, true)
		reason := "нет сети"
		if result, err := Verify(root, "P001.1.1", &reason, false, nil, nil); err != nil || result.Code != 0 {
			t.Fatalf("Verify(skip) = %#v, %v", result, err)
		}
		result, err := Finish(root, "P001.1.1", []string{"h"}, nil, nil, nil, nil)
		if err != nil || result.Code != 0 {
			t.Fatalf("Finish() = %#v, %v", result, err)
		}
		if !strings.Contains(result.Stdout, "P001.1.1: verify passed:") || strings.Contains(result.Stdout, "verify reused") {
			t.Fatalf("Finish() reused a skip record: %q", result.Stdout)
		}
		if got := strings.Join(verifyMarkerLines(t, marker), ","); got != "verify,gate" {
			t.Fatalf("verify marker = %q, want the real verify to run", got)
		}
		if got := readPlanText(t, root); strings.Contains(got, "Verify skipped:") {
			t.Fatalf("cleared skip reason remained in Handoff:\n%s", got)
		}
	})

	t.Run("explicit skip is never reused and reaches Handoff", func(t *testing.T) {
		root, marker := startFinishMarkerUnit(t, true)
		if result, err := Verify(root, "P001.1.1", nil, false, nil, nil); err != nil || result.Code != 0 {
			t.Fatalf("Verify() = %#v, %v", result, err)
		}
		reason := "docs-only: CHANGELOG.md changed after the green verify"
		result, err := Finish(root, "P001.1.1", []string{"h"}, nil, &reason, nil, nil)
		if err != nil || result.Code != 0 {
			t.Fatalf("Finish(skip) = %#v, %v", result, err)
		}
		if !strings.Contains(result.Stdout, "verify skipped: "+reason) || strings.Contains(result.Stdout, "verify reused") {
			t.Fatalf("Finish(skip) output = %q", result.Stdout)
		}
		if got := strings.Join(verifyMarkerLines(t, marker), ","); got != "verify,gate" {
			t.Fatalf("finish --skip ran verify: %q", got)
		}
		want := "Verify skipped: " + reason
		if got := readPlanText(t, root); !strings.Contains(got, "- "+want+"\n") {
			t.Fatalf("diagnostic reason missing from Handoff:\n%s", got)
		}
		if got := gitCycle(t, root, "log", "-1", "--format=%B"); !strings.Contains(got, want) {
			t.Fatalf("diagnostic reason missing from commit message: %q", got)
		}
	})

	t.Run("done unit with pending commit", func(t *testing.T) {
		root, marker := startFinishMarkerUnit(t, true)
		verifyAndDoneCommitUnit(t, root, nil)
		result, err := Finish(root, "P001.1.1", nil, nil, nil, nil, nil)
		if err != nil || result.Code != 0 {
			t.Fatalf("Finish() = %#v, %v", result, err)
		}
		lines := strings.Split(strings.TrimSuffix(result.Stdout, "\n"), "\n")
		if len(lines) < 2 || lines[0] != "P001.1.1: verify reused (tree unchanged since the last verify)" || !strings.HasSuffix(lines[1], " P001.1.1: unit") {
			t.Fatalf("Finish() output = %q", result.Stdout)
		}
		if got := strings.Join(verifyMarkerLines(t, marker), ","); got != "verify,gate" {
			t.Fatalf("verify ran again for a pending commit: %q", got)
		}
		if got := gitCycle(t, root, "status", "--porcelain"); got != "" {
			t.Fatalf("worktree after Finish() = %q", got)
		}
	})

	t.Run("format version is checked on reuse", func(t *testing.T) {
		root, marker := startFinishMarkerUnit(t, true)
		if result, err := Verify(root, "P001.1.1", nil, false, nil, nil); err != nil || result.Code != 0 {
			t.Fatalf("Verify() = %#v, %v", result, err)
		}
		checkVersion := func(string) error { return errors.New("format version 1, expected 3") }
		result, err := Finish(root, "P001.1.1", []string{"h"}, nil, nil, nil, checkVersion)
		if err != nil || result.Code != clierrors.EXIT_FORMAT || !strings.Contains(result.Stderr, "format version 1, expected 3") {
			t.Fatalf("Finish() with old format = %#v, %v", result, err)
		}
		if got := strings.Join(verifyMarkerLines(t, marker), ","); got != "verify,gate" {
			t.Fatalf("verify ran despite the format error: %q", got)
		}
		if got := gitCycle(t, root, "log", "--format=%s"); got != "initial\n" {
			t.Fatalf("unexpected commit with the format error: %q", got)
		}
	})

	t.Run("frozen plan is checked on reuse", func(t *testing.T) {
		root, marker := startFinishMarkerUnit(t, true)
		if result, err := Verify(root, "P001.1.1", nil, false, nil, nil); err != nil || result.Code != 0 {
			t.Fatalf("Verify() = %#v, %v", result, err)
		}
		writeCycleFile(t, root, commitPlanPath, strings.Replace(finishVerifyPlan(`echo verify >> "$DOCFLOW_TEST_VERIFY_LOG"`, ""), "status: active\n", "status: frozen\n", 1))
		result, err := Finish(root, "P001.1.1", []string{"h"}, nil, nil, nil, nil)
		if err != nil || result.Code != clierrors.EXIT_FORMAT || !strings.Contains(result.Stderr, "is frozen") {
			t.Fatalf("Finish() on a frozen plan = %#v, %v", result, err)
		}
		if got := strings.Join(verifyMarkerLines(t, marker), ","); got != "verify,gate" {
			t.Fatalf("verify ran on a frozen plan: %q", got)
		}
	})
}

func TestCommitNestedRepository(t *testing.T) {
	root := makeCommitProject(t, commitPlan(" "), map[string]string{".gitignore": "deps/module/\n", "a.py": "print(1)\n"})
	nested := filepath.Join(root, "deps", "module")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	gitCycle(t, nested, "init", "-q")
	gitCycle(t, nested, "config", "user.name", "docflow test")
	gitCycle(t, nested, "config", "user.email", "test@example.invalid")
	writeCycleFile(t, root, "deps/module/b.py", "print(1)\n")
	gitCycle(t, nested, "add", "-A")
	gitCycle(t, nested, "commit", "-q", "-m", "initial nested")
	repos := func(string) ([]string, error) { return []string{"deps/module"}, nil }
	startCommitUnit(t, root)
	writeCycleFile(t, root, "a.py", "print(2)\n")
	writeCycleFile(t, root, "deps/module/b.py", "print(2)\n")
	verifyAndDoneCommitUnit(t, root, repos)
	result, err := Commit(root, "P001.1.1", repos)
	if err != nil || result.Code != 0 {
		t.Fatalf("Commit() = %#v, %v", result, err)
	}
	if !strings.Contains(result.Stdout, "deps/module ") || !strings.Contains(result.Stdout, "deps/module/b.py\n") {
		t.Fatalf("nested commit output = %q", result.Stdout)
	}
	if got := gitCycle(t, nested, "status", "--porcelain"); got != "" {
		t.Fatalf("nested worktree after commit = %q", got)
	}
	if got := gitCycle(t, root, "status", "--porcelain"); got != "" {
		t.Fatalf("root worktree after commit = %q", got)
	}
	message := gitCycle(t, root, "log", "-1", "--format=%B")
	if !strings.Contains(message, "Repo: deps/module ") {
		t.Fatalf("root commit message lacks nested commit record: %q", message)
	}
}

func TestCommitReplan(t *testing.T) {
	plan := strings.Replace(commitPlan("!"), "### [!] P001.1.1", "### [~] P001.1.1", 1)
	t.Run("plan only", func(t *testing.T) {
		root := makeCommitProject(t, commitPlan("!"), map[string]string{"a.py": "print(1)\n"})
		writeCycleFile(t, root, commitPlanPath, plan)
		writeCycleFile(t, root, "a.py", "print(2)\n")
		writeCycleFile(t, root, "untracked.txt", "new\n")
		sha, err := CommitReplan(root, commitPlanPath, "P001.1.1")
		if err != nil || sha == "" {
			t.Fatalf("CommitReplan() = %q, %v", sha, err)
		}
		if got := strings.TrimSpace(gitCycle(t, root, "log", "-1", "--format=%s")); got != "P001: replan P001.1.1" {
			t.Fatalf("commit subject = %q", got)
		}
		if got := strings.Fields(gitCycle(t, root, "show", "--name-only", "--format=")); len(got) != 1 || got[0] != commitPlanPath {
			t.Fatalf("committed paths = %#v", got)
		}
		status := gitCycle(t, root, "status", "--porcelain")
		if !strings.Contains(status, " M a.py") || !strings.Contains(status, "?? untracked.txt") {
			t.Fatalf("other tree changes were not left behind: %q", status)
		}
	})

	t.Run("staged other files stay staged", func(t *testing.T) {
		root := makeCommitProject(t, commitPlan("!"), map[string]string{"a.py": "print(1)\n"})
		writeCycleFile(t, root, commitPlanPath, plan)
		writeCycleFile(t, root, "a.py", "print(2)\n")
		gitCycle(t, root, "add", "a.py")
		if _, err := CommitReplan(root, commitPlanPath, "P001.1.1"); err != nil {
			t.Fatal(err)
		}
		status := gitCycle(t, root, "status", "--porcelain")
		if !strings.Contains(status, "M  a.py") {
			t.Fatalf("staged change was not preserved: %q", status)
		}
	})

	t.Run("hook failure", func(t *testing.T) {
		root := makeCommitProject(t, commitPlan("!"), map[string]string{"a.py": "print(1)\n"})
		writeCycleFile(t, root, ".git/hooks/pre-commit", "#!/bin/sh\necho 'hook says no' >&2\nexit 1\n")
		if err := os.Chmod(filepath.Join(root, ".git/hooks/pre-commit"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := CommitReplan(root, commitPlanPath, "P001.1.1"); err == nil || errorExitCode(err) != 4 || !strings.Contains(err.Error(), "hook says no") {
			t.Fatalf("CommitReplan() hook error = %v", err)
		}
	})

	t.Run("git failure", func(t *testing.T) {
		root := makeCommitProject(t, commitPlan("!"), map[string]string{"a.py": "print(1)\n"})
		if _, err := CommitReplan(root, "docs/plans/P002-none.md", "P002.1.1"); err == nil || !strings.Contains(err.Error(), "git commit failed:") {
			t.Fatalf("CommitReplan() git error = %v", err)
		}
	})
}

func TestHeadMovedReportsNewCommit(t *testing.T) {
	root := makeCommitProject(t, commitPlan("~"), map[string]string{"a.py": "print(1)\n"})
	before, err := Heads(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	writeCycleFile(t, root, "a.py", "print(2)\n")
	gitCycle(t, root, "add", "a.py")
	gitCycle(t, root, "commit", "-q", "-m", "agent commit")
	plan, err := formatPlanForTest(t, root)
	if err != nil {
		t.Fatal(err)
	}
	movement, err := HeadMoved(root, before, plan, "P001.1.1", nil)
	if err != nil || movement == nil || movement.Kind != "commits" || len(movement.Commits) != 1 || !strings.HasSuffix(movement.Commits[0], "agent commit") {
		t.Fatalf("HeadMoved() = %#v, %v", movement, err)
	}
}

func formatPlanForTest(t *testing.T, root string) (*format.Plan, error) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(commitPlanPath)))
	if err != nil {
		return nil, err
	}
	return format.ParsePlan(string(content), commitPlanPath)
}

func TestCommitRefusesSecretFiles(t *testing.T) {
	root := makeCommitProject(t, commitPlan(" "), map[string]string{"a.py": "print(1)\n"})
	startCommitUnit(t, root)
	writeCycleFile(t, root, "a.py", "print(2)\n")
	writeCycleFile(t, root, ".env", "TOKEN=x\n")
	writeCycleFile(t, root, ".env.example", "TOKEN=\n")
	verifyAndDoneCommitUnit(t, root, nil)
	result, err := Commit(root, "P001.1.1", nil)
	if err == nil || !strings.Contains(err.Error(), ".env (secret file name)") || strings.Contains(err.Error(), ".env.example") {
		t.Fatalf("Commit() = %#v, %v", result, err)
	}
	if errorExitCode(err) != 5 {
		t.Fatalf("exit code = %d", errorExitCode(err))
	}
	if got := gitCycle(t, root, "diff", "--cached", "--name-only"); strings.Contains(got, ".env\n") {
		t.Fatalf(".env still staged: %q", got)
	}
	t.Setenv(AllowStagedEnv, "1")
	if result, err := Commit(root, "P001.1.1", nil); err != nil || result.Code != 0 {
		t.Fatalf("Commit() with allow = %#v, %v", result, err)
	}
}

func TestCommitRefusesTokenInContent(t *testing.T) {
	root := makeCommitProject(t, commitPlan(" "), map[string]string{"a.py": "print(1)\n"})
	startCommitUnit(t, root)
	writeCycleFile(t, root, "a.py", "print(2)\nKEY = \"AKIA"+"ABCDEFGHIJKLMNOP\"\n")
	writeCycleFile(t, root, "b.py", "print(3)\n")
	verifyAndDoneCommitUnit(t, root, nil)
	result, err := Commit(root, "P001.1.1", nil)
	if err == nil || !strings.Contains(err.Error(), "a.py (token: AWS access key)") || strings.Contains(err.Error(), "b.py") {
		t.Fatalf("Commit() = %#v, %v", result, err)
	}
	if errorExitCode(err) != 5 {
		t.Fatalf("exit code = %d", errorExitCode(err))
	}
	t.Setenv(AllowStagedEnv, "1")
	if result, err := Commit(root, "P001.1.1", nil); err != nil || result.Code != 0 {
		t.Fatalf("Commit() with allow = %#v, %v", result, err)
	}
}

// TestCommitRefusesAgentSessionTranscript reproduces the pilot: an HTML export
// of an agent session was in the tree while a unit ran, and `git add -A` put it
// into the unit's commit. A snapshot of untracked paths at the unit's start
// would not help: `prompt` refuses to start a unit on a dirty tree, so the
// export arrives later. The commit refuses the export and keeps the unit's
// own new files for the commit that follows its removal.
func TestCommitRefusesAgentSessionTranscript(t *testing.T) {
	root := makeCommitProject(t, commitPlan(" "), map[string]string{"a.py": "print(1)\n"})
	const export = "session-export.html"
	writeCycleFile(t, root, export, "<html></html>\n")
	if result, err := Prompt(root, "P001.1.1", nil); err != nil || result.Code != 5 || !strings.Contains(result.Stderr, "?? "+export) {
		t.Fatalf("Prompt() on a tree with an untracked export = %#v, %v", result, err)
	}
	if err := os.Remove(filepath.Join(root, export)); err != nil {
		t.Fatal(err)
	}
	prompt, err := Prompt(root, "P001.1.1", nil)
	if err != nil || prompt.Code != 0 {
		t.Fatalf("Prompt() = %#v, %v", prompt, err)
	}
	rendered := strings.ReplaceAll(html.EscapeString(prompt.Stdout), "`Do:`", "<code>Do:</code>")
	writeCycleFile(t, root, export, "<html><body><div class=\"user\">"+strings.ReplaceAll(rendered, "\n", "<br>\n")+"</div></body></html>\n")
	writeCycleFile(t, root, "a.py", "print(2)\n")
	writeCycleFile(t, root, "b.py", "print(3)\n")
	verifyAndDoneCommitUnit(t, root, nil)
	before := gitCycle(t, root, "rev-parse", "HEAD")
	result, err := Commit(root, "P001.1.1", nil)
	if err == nil || !strings.Contains(err.Error(), "  "+export+" (agent session transcript)") || strings.Contains(err.Error(), "b.py") {
		t.Fatalf("Commit() = %#v, %v", result, err)
	}
	if errorExitCode(err) != 5 {
		t.Fatalf("exit code = %d", errorExitCode(err))
	}
	if got := gitCycle(t, root, "rev-parse", "HEAD"); got != before {
		t.Fatalf("HEAD moved to %s", got)
	}
	if got := gitCycle(t, root, "diff", "--cached", "--name-only"); got != "" {
		t.Fatalf("index not reset: %q", got)
	}
	if err := os.Remove(filepath.Join(root, export)); err != nil {
		t.Fatal(err)
	}
	finished, err := Finish(root, "P001.1.1", nil, nil, nil, nil, nil)
	if err != nil || finished.Code != 0 {
		t.Fatalf("Finish() after removing the export = %#v, %v", finished, err)
	}
	files := strings.Fields(gitCycle(t, root, "show", "--name-only", "--format=", "HEAD"))
	sort.Strings(files)
	if want := []string{"a.py", "b.py", commitPlanPath}; !equalStrings(files, want) {
		t.Fatalf("committed files = %v, want %v", files, want)
	}
}

func TestTranscriptReason(t *testing.T) {
	if !strings.Contains(strings.Join(strings.Fields(cycleText), " "), TranscriptMarker) {
		t.Fatalf("cycleText lost the transcript marker %q", TranscriptMarker)
	}
	jsonText, err := json.Marshal(map[string]string{"text": strings.ReplaceAll(cycleText, "{id}", "P001.1.1")})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, content := range map[string]string{
		"export.json":   string(jsonText),
		"rewrapped.txt": "1. Do exactly what Do: says,\n   no less  and no more.\n",
		"code.py":       "print('no less and no more')\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		want := ""
		if name != "code.py" {
			want = "agent session transcript"
		}
		if got := transcriptReason(path); got != want {
			t.Errorf("transcriptReason(%s) = %q, want %q", name, got, want)
		}
	}
}

// Git ends a header name that has a space with a tab and quotes non-ASCII
// names by default; the token check must still name such files.
func TestCommitRefusesTokenInOddPaths(t *testing.T) {
	root := makeCommitProject(t, commitPlan(" "), map[string]string{"a.py": "print(1)\n"})
	startCommitUnit(t, root)
	writeCycleFile(t, root, "a.py", "print(2)\n")
	key := "KEY = \"AKIA" + "ABCDEFGHIJKLMNOP\"\n"
	writeCycleFile(t, root, "with space.py", key)
	writeCycleFile(t, root, "ключ.py", key)
	verifyAndDoneCommitUnit(t, root, nil)
	_, err := Commit(root, "P001.1.1", nil)
	if err == nil {
		t.Fatal("Commit() accepted tokens in files with odd names")
	}
	for _, want := range []string{"  with space.py (token: AWS access key)\n", "  ключ.py (token: AWS access key)\n"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error misses %q: %v", want, err)
		}
	}
}

func TestDiffHeaderPath(t *testing.T) {
	for header, want := range map[string]string{
		"b/a.go":            "a.go",
		"b/with space.go\t": "with space.go",
		"b/crlf.go\r":       "crlf.go",
		`"b/\321\202.go"`:   "т.go",
		`"b/quote\".go"`:    `quote".go`,
		"/dev/null":         "",
	} {
		if got := diffHeaderPath(header); got != want {
			t.Errorf("diffHeaderPath(%q) = %q, want %q", header, got, want)
		}
	}
}

// TestCommitWaitsForAHeldIndexLock: an editor polling git status holds
// index.lock for a moment while the runner commits a unit; the commit is
// repeated instead of stopping the run on commit-pending.
func TestCommitWaitsForAHeldIndexLock(t *testing.T) {
	root := makeCommitProject(t, commitPlan("!"), map[string]string{"a.py": "print(1)\n"})
	writeCycleFile(t, root, "a.py", "print(2)\n")
	gitCycle(t, root, "add", "a.py")
	lock := filepath.Join(root, ".git", "index.lock")
	if err := os.WriteFile(lock, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(300 * time.Millisecond)
		_ = os.Remove(lock)
	}()
	result, _, err := traceCommit(root, []string{"-m", "P001.1.1: locked"}, nil, false)
	if err != nil || result.code != 0 {
		t.Fatalf("commit under a held lock = %d %s, %v", result.code, result.stderr, err)
	}
	if got := strings.TrimSpace(gitCycle(t, root, "log", "-1", "--format=%s")); got != "P001.1.1: locked" {
		t.Fatalf("commit subject = %q", got)
	}
}
