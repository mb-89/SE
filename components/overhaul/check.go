// se:template se/go-package 1.0.0

package overhaul

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// The code check (`se overhaul check`, the commit hook's and hygiene's check `code`): no block
// written twice and no definition nothing reaches, not even a test, in the code (SE's scripts and
// the Go files), each class at its level in se.toml `[overhaul]`, error built in, with no baseline.

// CheckRemedies are each class's remedy.
var CheckRemedies = map[string]string{
	"duplicate_blocks": fmt.Sprintf("make one helper each place calls (des-005): no block of %d lines or more is "+
		"written twice in the code (scripts/*.py and the Go files), imports and the script entry aside", Window),
	"dead_code": "delete each: nothing reaches it, not even a test (des-015)",
}

// checkClasses are the code check's classes in the order it reports them.
var checkClasses = []string{"duplicate_blocks", "dead_code"}

// unparsed names each file of the code that does not parse, which the check refuses to judge.
func unparsed(code *codeModel) []string {
	var found []string
	for file, tree := range code.python {
		if !tree.ok {
			found = append(found, file)
		}
	}
	for file, parsed := range code.golang {
		if !parsed.ok {
			found = append(found, file)
		}
	}
	sort.Strings(found)
	return found
}

// CodeFindings are what the check refuses, by class: each duplicate block, and each definition
// nothing reaches, not even a test.
func CodeFindings(c *Checkout) (map[string][]string, error) {
	code := model(c.Scripts, c.Go, c.GoTests)
	if broken := unparsed(code); len(broken) > 0 {
		return nil, fmt.Errorf("these files do not parse, so the check cannot read them: %s", strings.Join(broken, ", "))
	}
	found := map[string][]string{"duplicate_blocks": {}, "dead_code": {}}
	for _, block := range duplicateBlocks(code) {
		found["duplicate_blocks"] = append(found["duplicate_blocks"], fmt.Sprintf("%d lines: %s and %s", block.Lines, block.A, block.B))
	}
	for _, item := range unreached(code, c.Tests, c.Authored, c.Templates) {
		if !item.Tests {
			found["dead_code"] = append(found["dead_code"], item.At+" "+item.What)
		}
	}
	return found, nil
}

// CodeCheck is the code check of root: the lines it prints and those that refuse, each class with
// findings at level error refusing, at warn printed while its cases are fixed. It reads the files,
// not git's history, so it runs on a commit check's copy of the index.
func CodeCheck(ctx context.Context, root string) ([]string, []string, error) {
	table, err := settings(root)
	if err != nil {
		return nil, nil, err
	}
	found, err := levels(root, table, CheckLevels)
	if err != nil {
		return nil, nil, err
	}
	c, err := ReadCheckout(ctx, root, false, Python{})
	if err != nil {
		return nil, nil, err
	}
	findings, err := CodeFindings(c)
	if err != nil {
		return nil, nil, err
	}
	var lines, refused []string
	for _, key := range checkClasses {
		items := findings[key]
		if len(items) == 0 {
			continue
		}
		said := []string{fmt.Sprintf("%s: %s: %d found; %s", found[key], key, len(items), CheckRemedies[key])}
		for _, item := range items {
			said = append(said, "  "+item)
		}
		lines = append(lines, said...)
		if found[key] == "error" {
			refused = append(refused, said...)
		}
	}
	return lines, refused, nil
}
