package i18n

import "testing"

func TestParse(t *testing.T) {
	valid := map[string]Lang{
		"en": EN, "EN": EN, " english ": EN,
		"fr": FR, "FR": FR, "français": FR, "french": FR,
	}
	for input, want := range valid {
		got, ok := Parse(input)
		if !ok || got != want {
			t.Errorf("Parse(%q) = (%q, %v), want (%q, true)", input, got, ok, want)
		}
	}
	if _, ok := Parse("de"); ok {
		t.Error("Parse(de) should fail")
	}
}

func TestTranslations(t *testing.T) {
	t.Cleanup(func() { Set(EN) })

	Set(EN)
	if got := T("Password"); got != "Password" {
		t.Errorf("EN Password = %q", got)
	}

	Set(FR)
	if got := T("Password"); got != "Mot de passe" {
		t.Errorf("FR Password = %q", got)
	}
	if got := T("not a real key"); got != "not a real key" {
		t.Errorf("missing key fallback = %q", got)
	}
	if got := Tf("%d %s", 3, "jours"); got != "3 jours" {
		t.Errorf("Tf = %q", got)
	}
	if Current() != FR {
		t.Errorf("Current = %q, want fr", Current())
	}

	for key, value := range fr {
		if value == "" {
			t.Errorf("fr[%q] is empty", key)
		}
		if key == value {
			t.Errorf("fr[%q] is not translated", key)
		}
	}
}
