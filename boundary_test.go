package cssparser

import "testing"

func TestInclusiveLimits(t *testing.T) {
	state, err := newParserState("a", NewSettings().WithMaxNestingDepth(1).WithMaxValues(1), 1)
	if err != nil {
		t.Fatal(err)
	}
	for name, step := range map[string]func() error{"depth": state.enterDepth, "values": state.countValue} {
		if err := step(); err != nil {
			t.Errorf("%s at limit: %v", name, err)
		}
		if step() == nil {
			t.Errorf("%s exceeded limit", name)
		}
	}
}

func TestDeclarationWithLineOnly(t *testing.T) {
	d := NewDeclaration("color", 3)
	if d.LineNumber() != 3 || d.HasColumnNumber() {
		t.Fatal("expected line 3 without a column")
	}
}
