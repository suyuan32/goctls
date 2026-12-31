package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestEntVersionFlags(t *testing.T) {
	for _, verb := range []string{"generate", "check"} {
		c := entCommand()
		c.SetArgs([]string{"version", verb, "--dir", t.TempDir()})
		c.SilenceUsage = true
		c.SilenceErrors = true
		if err := c.Execute(); err == nil || err.Error() != "--module is required" {
			t.Fatalf("%s: %v", verb, err)
		}
	}
}

// Use a temporary module so the generator can be tested before common is released.
func TestEntVersionRoundTrip(t *testing.T) {
	common := os.Getenv("MIGRATION_TEST_COMMON")
	if common == "" {
		t.Skip("set MIGRATION_TEST_COMMON to a common checkout")
	}
	dir := t.TempDir()
	t.Setenv("GOWORK", "off")
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		if data, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s %v", args, data, err)
		}
	}
	for _, file := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join(common, file))
		if err != nil {
			t.Fatal(err)
		}
		write(file, string(data))
	}
	run("mod", "edit", "-module=example.org/demo", "-require=github.com/suyuan32/simple-admin-common@v0.0.0", "-replace=github.com/suyuan32/simple-admin-common="+filepath.ToSlash(common))
	if err := os.Mkdir(filepath.Join(dir, "migrate"), 0755); err != nil {
		t.Fatal(err)
	}
	write("migrate/schema.go", `package migrate
import "entgo.io/ent/dialect/sql/schema"
var Tables=[]*schema.Table{schema.NewTable("records")}`)
	if err := versionFiles(dir, "demo", true); err == nil {
		t.Fatal("accepted missing manifest")
	}
	if _, err := os.Stat(filepath.Join(dir, "version")); !os.IsNotExist(err) {
		t.Fatal("check wrote files")
	}
	if err := versionFiles(dir, "demo", false); err != nil {
		t.Fatal(err)
	}
	if err := versionFiles(dir, "demo", true); err != nil {
		t.Fatal(err)
	}
	run("test", "-mod=readonly", "./version")
	write("version/migration_gen.go", "package version")
	if err := versionFiles(dir, "demo", false); err == nil {
		t.Fatal("overwrote handwritten code")
	}
}
