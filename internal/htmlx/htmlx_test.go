package htmlx

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestElementsEscapingAndFlags(t *testing.T) {
	got := Div(
		ID("profile"),
		Class("settings-card", "", "fit-total"),
		If(true, Data("swap", "1")),
		If(false, Hidden(true)),
		H2(Text(`Tom & <Jerry>`)),
		Input(Type("number"), Name("birth_year"), Value(`19"89`), Disabled(true), Required(false)),
	).String()

	want := `<div id="profile" class="settings-card fit-total" data-swap="1"><h2>Tom &amp; &lt;Jerry&gt;</h2><input type="number" name="birth_year" value="19&#34;89" disabled></div>`
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDataScriptEscapesClosingTags(t *testing.T) {
	got := DataScript("payload", map[string]string{
		"danger": "</script><!--x-->",
	}).String()
	if strings.Count(got, "</script>") != 1 || strings.Contains(got, "<!--") {
		t.Fatalf("unescaped closing script sequence in %s", got)
	}
	const prefix = `<script type="application/json" data-m30-json="payload">`
	const suffix = `</script>`
	if !strings.HasPrefix(got, prefix) || !strings.HasSuffix(got, suffix) {
		t.Fatalf("unexpected wrapper: %s", got)
	}
	var parsed map[string]string
	if err := json.Unmarshal([]byte(got[len(prefix):len(got)-len(suffix)]), &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if parsed["danger"] != "</script><!--x-->" {
		t.Fatalf("round-trip = %q", parsed["danger"])
	}
}
