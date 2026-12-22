package cssparser_test

import (
	"testing"

	cssparser "github.com/bowerbird-si/laravel-go-css-parser"
)

// The deprecated `Rule` names of sabberworm/php-css-parser 9.x.
func TestLegacyRuleNamesMatchDeclarationNames(t *testing.T) {
	var first cssparser.Rule = cssparser.NewDeclaration("color", 1, 0)
	first.SetRule("margin")
	first.SetValue(cssparser.NewSize(1, "", false))
	second := cssparser.NewDeclaration("color", 2, 0)
	if got := first.GetRule(); got != "margin" {
		t.Fatalf("GetRule() = %q, want margin", got)
	}

	rules := cssparser.NewRuleSet()
	rules.AddRule(first)
	rules.AddRule(second)
	if got, want := len(rules.GetRules()), len(rules.Declarations()); got != want {
		t.Fatalf("GetRules() has %d declarations, Declarations() %d", got, want)
	}
	if got := len(rules.GetRules("color")); got != 1 {
		t.Fatalf(`GetRules("color") has %d declarations, want 1`, got)
	}
	if got, want := len(rules.GetRulesAssoc()), len(rules.DeclarationsAssociative()); got != want {
		t.Fatalf("GetRulesAssoc() has %d declarations, DeclarationsAssociative() %d", got, want)
	}

	rules.RemoveRule(second)
	if got := len(rules.GetRules()); got != 1 {
		t.Fatalf("RemoveRule left %d declarations, want 1", got)
	}
	// A pattern is a property name, or a prefix that ends in `-`.
	rules.RemoveMatchingRules("color")
	rules.RemoveMatchingRules("mar")
	if got := len(rules.GetRules()); got != 1 {
		t.Fatalf("RemoveMatchingRules removed the declaration named margin")
	}
	rules.RemoveMatchingRules("margin")
	if got := len(rules.GetRules()); got != 0 {
		t.Fatalf("RemoveMatchingRules left %d declarations, want 0", got)
	}

	rules.SetRules([]*cssparser.Declaration{second})
	if got := len(rules.GetRules()); got != 1 {
		t.Fatalf("SetRules left %d declarations, want 1", got)
	}
	rules.RemoveAllRules()
	if got := len(rules.GetRules()); got != 0 {
		t.Fatalf("RemoveAllRules left %d declarations, want 0", got)
	}
}

func TestLegacyRuleNamesOnAtRuleSets(t *testing.T) {
	first := cssparser.NewDeclaration("color", 1, 0)
	second := cssparser.NewDeclaration("margin", 2, 0)

	set := cssparser.NewAtRuleSet("media", "screen")
	set.AddRule(first)
	set.AddRule(second)
	if got, want := len(set.GetRules()), len(set.Declarations()); got != want {
		t.Fatalf("GetRules() has %d declarations, Declarations() %d", got, want)
	}
	if got := len(set.GetRules("margin")); got != 1 {
		t.Fatalf(`GetRules("margin") has %d declarations, want 1`, got)
	}
	if got, want := len(set.GetRulesAssoc()), len(set.DeclarationsAssociative()); got != want {
		t.Fatalf("GetRulesAssoc() has %d declarations, DeclarationsAssociative() %d", got, want)
	}

	set.RemoveRule(second)
	if got := len(set.GetRules()); got != 1 {
		t.Fatalf("RemoveRule left %d declarations, want 1", got)
	}
	set.RemoveMatchingRules("color")
	if got := len(set.GetRules()); got != 0 {
		t.Fatalf("RemoveMatchingRules left %d declarations, want 0", got)
	}

	set.SetRules([]*cssparser.Declaration{second, first})
	if got := len(set.GetRules()); got != 2 {
		t.Fatalf("SetRules left %d declarations, want 2", got)
	}
	set.RemoveAllRules()
	if got := len(set.GetRules()); got != 0 {
		t.Fatalf("RemoveAllRules left %d declarations, want 0", got)
	}
}
