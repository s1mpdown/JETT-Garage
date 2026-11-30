package main

// Installer self-heal tests (v1.3.6): the fresh-file helper, the
// rebuild classifier, and the guarantee that a brace-balanced file
// (however many other plugins it carries) is never replaced, only
// inserted into. The Windows file-writing half in teleInstall is not
// exercisable from Linux; everything it decides goes through here.

import (
	"encoding/json"
	"strings"
	"testing"
)

// ---- freshPluginJSON ----

func TestFreshPluginJSONParses(t *testing.T) {
	fresh := freshPluginJSON()
	if !strings.Contains(fresh, pluginJSONBlock) {
		t.Fatal("fresh file must contain the standard plugin block verbatim")
	}
	var doc map[string]map[string]interface{}
	if err := json.Unmarshal([]byte(fresh), &doc); err != nil {
		t.Fatalf("fresh file does not parse: %v\n%s", err, fresh)
	}
	block, ok := doc[pluginDLLName]
	if !ok {
		t.Fatalf("fresh file has no entry for %s\n%s", pluginDLLName, fresh)
	}
	if got := block[" Enabled"]; got != float64(1) {
		t.Fatalf(`fresh file " Enabled" = %v, want 1`, got)
	}
}

func TestFreshPluginJSONIsAFixedPoint(t *testing.T) {
	// A file the installer wrote fresh must read back as "already
	// enabled" on the next install — no change, no rewrite.
	out, changed := ensurePluginEnabled(freshPluginJSON())
	if changed || out != freshPluginJSON() {
		t.Fatalf("fresh file should be a no-op for ensurePluginEnabled: changed=%v\n%s", changed, out)
	}
	if pluginJSONNeedsRebuild(freshPluginJSON()) {
		t.Fatal("fresh file must not classify as needing a rebuild")
	}
}

// ---- pluginJSONNeedsRebuild ----

func TestPluginJSONNeedsRebuild(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"empty", "", true},
		{"whitespace only", "  \n\t \r\n", true},
		{"garbage without braces", "this is not json at all", true},
		{"open brace alone", "{", true},
		{"close brace alone", "}", true},
		{"unclosed object", "{\n  \"ChatTransceiver.dll\": {\n", true},
		{"empty object", "{}", false},
		{"empty object spaced", "{\n}\n", false},
		{"other plugin only", "{\n  \"ChatTransceiver.dll\": {\n    \" Enabled\": 1\n  }\n}\n", false},
		{"already enabled", "{\n  \"" + pluginDLLName + "\": {\n    \" Enabled\": 1\n  }\n}\n", false},
		{"present but off", "{\n  \"" + pluginDLLName + "\": {\n    \" Enabled\": 0\n  }\n}\n", false},
	}
	for _, c := range cases {
		if got := pluginJSONNeedsRebuild(c.in); got != c.want {
			t.Errorf("%s: pluginJSONNeedsRebuild = %v, want %v", c.name, got, c.want)
		}
	}
}

// ---- the never-replace guarantee ----

func TestBalancedFileIsInsertedIntoNeverReplaced(t *testing.T) {
	// A brace-balanced file with other plugins' entries must go
	// through insertion only: the other entries survive byte-for-byte
	// and the result is the original text plus our block.
	in := "{\n  \"ChatTransceiver.dll\": {\n    \" Enabled\": 1,\n    \"SomeOtherSetting\": 7\n  },\n  \"TrackIR\": {\n    \" Enabled\": 0\n  }\n}\n"
	if pluginJSONNeedsRebuild(in) {
		t.Fatal("balanced multi-plugin file must not classify for rebuild")
	}
	out, changed := ensurePluginEnabled(in)
	if !changed {
		t.Fatal("insertion should report a change")
	}
	if !strings.Contains(out, "\"ChatTransceiver.dll\": {\n    \" Enabled\": 1,\n    \"SomeOtherSetting\": 7\n  }") {
		t.Fatalf("other plugin's entry was altered:\n%s", out)
	}
	if !strings.Contains(out, "\"TrackIR\": {\n    \" Enabled\": 0\n  }") {
		t.Fatalf("other plugin's entry was altered:\n%s", out)
	}
	if !strings.Contains(out, pluginJSONBlock) {
		t.Fatalf("our block missing after insertion:\n%s", out)
	}
	// The inserted result must itself parse and show the feed on.
	var doc map[string]map[string]interface{}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("inserted result does not parse: %v\n%s", err, out)
	}
	if got := doc[pluginDLLName][" Enabled"]; got != float64(1) {
		t.Fatalf(`inserted result " Enabled" = %v, want 1`, got)
	}
}
