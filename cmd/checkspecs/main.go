// Checkspecs compares the test specs in docs/specs with the tests: each case has one test with the
// same title, and each test has a case.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const specs = "docs/specs"

var (
	ruleStart = regexp.MustCompile(`(?m)^### Requirement: `)
	caseStart = regexp.MustCompile(`(?m)^#### Scenario: `)
	anyTitle  = regexp.MustCompile(`(?m)^#{3,} .*$`)
	must      = regexp.MustCompile(`\bMUST\b`)
)

func main() {
	log.SetFlags(0)
	cases, problems, err := readSpecs()
	if err != nil {
		log.Fatal(err)
	}
	tests, unclear, err := readTests()
	if err != nil {
		log.Fatal(err)
	}
	problems = slices.Concat(problems, unclear, compare(cases, tests))
	for _, problem := range problems {
		fmt.Println(problem)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
	fmt.Printf("%d cases, each with its test\n", len(cases))
}

// places tells for each title where it is found.
type places map[string][]string

func readSpecs() (cases places, problems []string, err error) {
	files, err := filepath.Glob(specs + "/*.md")
	if err != nil {
		return nil, nil, err
	}
	cases = places{}
	for _, file := range files {
		if filepath.Base(file) == "README.md" {
			continue
		}
		text, err := os.ReadFile(file)
		if err != nil {
			return nil, nil, err
		}
		problems = append(problems, readSpec(file, string(text), cases)...)
	}
	if len(cases) == 0 {
		problems = append(problems, specs+": no cases found")
	}
	return cases, problems, nil
}

func readSpec(file, text string, cases places) (problems []string) {
	report := func(format string, args ...any) {
		problems = append(problems, file+": "+fmt.Sprintf(format, args...))
	}
	for _, title := range anyTitle.FindAllString(text, -1) {
		if !ruleStart.MatchString(title) && !caseStart.MatchString(title) {
			report("%q is neither a requirement nor a scenario", title)
		}
	}
	parts := ruleStart.Split(text, -1)
	if caseStart.MatchString(parts[0]) {
		report("a case stands before the first rule")
	}
	for _, rule := range parts[1:] {
		sections := caseStart.Split(rule, -1)
		name, wording, _ := strings.Cut(sections[0], "\n")
		if !must.MatchString(wording) {
			report("the rule %q has no MUST", name)
		}
		if len(sections) == 1 {
			report("the rule %q has no case", name)
		}
		for _, section := range sections[1:] {
			title, steps, _ := strings.Cut(section, "\n")
			title = strings.TrimSpace(title)
			cases[title] = append(cases[title], file)
			for _, step := range []string{"WHEN", "THEN"} {
				if !strings.Contains(steps, "- **"+step+"** ") {
					report("the case %q has no %s", title, step)
				}
			}
		}
	}
	return problems
}

func readTests() (tests places, problems []string, err error) {
	tests = places{}
	files := token.NewFileSet()
	err = filepath.WalkDir(".", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			title, ok := subtestTitle(node)
			if !ok {
				return true
			}
			place := files.Position(node.Pos()).String()
			text, isText := title.(*ast.BasicLit)
			if !isText {
				problems = append(problems, place+": the title of this test is not written out")
				return true
			}
			name, err := strconv.Unquote(text.Value)
			if err != nil {
				problems = append(problems, place+": "+err.Error())
				return true
			}
			tests[name] = append(tests[name], place)
			return true
		})
		return nil
	})
	return tests, problems, err
}

func subtestTitle(node ast.Node) (ast.Expr, bool) {
	call, ok := node.(*ast.CallExpr)
	if !ok || len(call.Args) != 2 {
		return nil, false
	}
	method, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || method.Sel.Name != "Run" {
		return nil, false
	}
	receiver, ok := method.X.(*ast.Ident)
	return call.Args[0], ok && receiver.Name == "t"
}

func compare(cases, tests places) (problems []string) {
	for _, title := range slices.Sorted(maps.Keys(cases)) {
		if found := cases[title]; len(found) > 1 {
			problems = append(problems, fmt.Sprintf("the case %q is there %d times: %s", title, len(found), strings.Join(found, ", ")))
		}
		if len(tests[title]) == 0 {
			problems = append(problems, fmt.Sprintf("%s: the case %q has no test", cases[title][0], title))
		}
	}
	for _, title := range slices.Sorted(maps.Keys(tests)) {
		if found := tests[title]; len(found) > 1 {
			problems = append(problems, fmt.Sprintf("the test %q is there %d times: %s", title, len(found), strings.Join(found, ", ")))
		}
		if len(cases[title]) == 0 {
			problems = append(problems, fmt.Sprintf("%s: the test %q has no case", tests[title][0], title))
		}
	}
	return problems
}
