package styles

import "testing"

func TestEveryDefaultExists(t *testing.T) {
	for _, k := range Kinds {
		if _, err := Lookup(k, Default(k)); err != nil {
			t.Errorf("default for %s is invalid: %v", k, err)
		}
	}
}

func TestAliasesResolve(t *testing.T) {
	cases := map[string]Kind{"tab": Completion, "delete": Backspace, "up": History, "typing": Typing}
	for in, want := range cases {
		got, err := ParseKind(in)
		if err != nil || got != want {
			t.Errorf("ParseKind(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if _, err := ParseKind("nonsense"); err == nil {
		t.Error("expected an error for an unknown kind")
	}
}
