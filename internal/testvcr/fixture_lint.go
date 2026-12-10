package testvcr

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"strconv"
	"strings"
)

// ScanGoFixtures checks string literals in the named Go fixtures for cassette
// lint patterns. Findings contain the literal's source line and rule name.
//
// Args:
//   - fixtures: Filesystem containing the Go fixtures.
//   - paths: Go source paths relative to fixtures.
//
// Returns:
//   - Findings for matching literals and files that could not be read or parsed.
func ScanGoFixtures(fixtures fs.FS, paths ...string) []Finding {
	var findings []Finding
	for _, path := range paths {
		findings = append(findings, scanGoFixture(fixtures, path)...)
	}
	return findings
}

func scanGoFixture(fixtures fs.FS, path string) []Finding {
	source, err := fs.ReadFile(fixtures, path)
	if err != nil {
		return []Finding{{Path: path, Rule: "read-error"}}
	}
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, path, source, parser.SkipObjectResolution)
	if err != nil {
		return []Finding{{Path: path, Rule: "parse-error"}}
	}

	var findings []Finding
	ast.Inspect(file, func(node ast.Node) bool {
		literal, ok := node.(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			return true
		}
		line := positions.PositionFor(literal.Pos(), false).Line
		value, err := strconv.Unquote(literal.Value)
		if err != nil {
			findings = append(findings, Finding{Path: path, Line: line, Rule: "parse-error"})
			return true
		}
		for _, rule := range lintRules {
			if matchesGoFixtureRule(rule, value) {
				findings = append(findings, Finding{Path: path, Line: line, Rule: rule.name})
			}
		}
		return true
	})
	return findings
}

func matchesGoFixtureRule(rule lintRule, value string) bool {
	if rule.name == "pgp-proton" {
		// The cassette rule expects serialized newlines in the armor.
		value = strings.ReplaceAll(value, "\n", `\n`)
	}
	for _, hit := range rule.re.FindAllString(value, -1) {
		if !isScrubPlaceholderHit(hit) {
			return true
		}
	}
	return false
}
