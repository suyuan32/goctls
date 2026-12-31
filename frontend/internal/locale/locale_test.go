package locale

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWrite(t *testing.T) {
	const ts = "  cloudFile: {\n    add: 'new',\n  },\n"
	const js = "  \"cloudFile\": {\n    \"add\": \"new\"\n  }"
	for _, tc := range []struct {
		name, ext, initial, field, want string
	}{
		{"empty TS", ".ts", "", ts, "export default {\n" + ts + "};\n"},
		{"TS without newline", ".ts", "export default {x: 'keep'};", ts, "export default {x: 'keep',\n" + ts + "};"},
		{"TS with comma", ".ts", "export default {\n  x: 'keep',\n};\n", ts, "export default {\n  x: 'keep',\n" + ts + "};\n"},
		{"empty JSON", ".json", "{}", js, "{\n" + js + "\n}"},
		{"compact JSON", ".json", `{"x":"keep"}`, js, "{\"x\":\"keep\",\n" + js + "\n}"},
		{"CRLF", ".json", "{\r\n  \"x\": 3\r\n}\r\n", js, "{\r\n  \"x\": 3,\r\n" + strings.ReplaceAll(js, "\n", "\r\n") + "\r\n}\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "system"+tc.ext)
			if err := os.WriteFile(path, []byte(tc.initial), 0o644); err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{path: tc.field}
			tpl := "export default {\n{{.localeData}}};\n"
			if tc.ext == ".json" {
				tpl = "{\n{{.localeData}}\n}\n"
			}
			check := func(want string, overwrite bool) {
				t.Helper()
				if err := Write(tpl, "cloudFile", overwrite, fields); err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if string(data) != want {
					t.Fatalf("got %q, want %q", data, want)
				}
			}
			check(tc.want, false)
			fields[path] = strings.Replace(tc.field, "new", "edited", 1)
			check(tc.want, false)
			check(strings.Replace(tc.want, "new", "edited", 1), true)
		})
	}
}

func TestWriteNewFiles(t *testing.T) {
	dir := t.TempDir()
	en, zh := filepath.Join(dir, "en.json"), filepath.Join(dir, "zh.json")
	fields := map[string]string{en: `"a": "Hello"`, zh: `"a": "你好"`}
	if err := Write("{{.localeData}}", "a", false, fields); err == nil {
		t.Fatal("expected malformed generated JSON to be rejected")
	}
	if err := Write("{ {{.localeData}} }", "a", false, fields); err != nil {
		t.Fatal(err)
	}
	for path, field := range fields {
		if data, err := os.ReadFile(path); err != nil || string(data) != "{ "+field+" }" {
			t.Fatalf("got %q, %v", data, err)
		}
	}
}

func TestWriteRejectsMalformedLocaleBeforeChangingEitherLanguage(t *testing.T) {
	for _, broken := range []string{":", "{", "[]", "{\"x\":1} trailing", "export default {"} {
		dir := t.TempDir()
		ext := ".json"
		if strings.HasPrefix(broken, "export") {
			ext = ".ts"
		}
		en := filepath.Join(dir, "en"+ext)
		zh := filepath.Join(dir, "zh"+ext)
		if err := os.WriteFile(zh, []byte(broken), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := Write("{}", "a", true, map[string]string{en: "a", zh: "a"}); err == nil || !strings.Contains(err.Error(), zh) {
			t.Errorf("expected an error naming %s for %q, got %v", zh, broken, err)
		}
		if _, err := os.Stat(en); !os.IsNotExist(err) {
			t.Errorf("unexpected English file for %q: %v", broken, err)
		}
		if data, err := os.ReadFile(zh); err != nil || string(data) != broken {
			t.Errorf("changed invalid locale %q: %s, %v", broken, data, err)
		}
	}
}

func TestOverwriteNestedJSON(t *testing.T) {
	data := `{"a":{"label":"}","b":{"x":1}},"keep":[3,2]}`
	got, err := updateJSON(data, "a", `"a": {"x":"updated"}`, true)
	if err != nil || got != `{"a":{"x":"updated"},"keep":[3,2]}` {
		t.Fatalf("unexpected result %s, %v", got, err)
	}
}

func TestCustomTSBlock(t *testing.T) {
	data := "export default {cloudFile: { x: 'keep' }};"
	if got, err := updateTS(data, "cloudFile", "  cloudFile: {\n  },\n", false); err != nil || got != data {
		t.Fatalf("existing field changed: %q, %v", got, err)
	}
	if _, err := updateTS(data, "cloudFile", "  cloudFile: {\n  },\n", true); err == nil {
		t.Fatal("expected an error instead of overwriting an unknown block format")
	}
}
