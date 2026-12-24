package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile creates a repository-relative file for a validation test.
func writeFile(t *testing.T, root, rel, body string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func minimalManifest() *Manifest {
	return &Manifest{
		ID:      "com.example.test",
		Name:    "Test Package",
		Version: "1.0.0",
		Schema:  []string{"schema/schema.dsl"},
		Expressions: []Expression{{
			Key:      "hello",
			Category: 1,
			Vari:     "com.example.test:hello",
			BodyFile: "expressions/hello.expr",
		}},
		Microservices: []Microservice{{
			Name:    "hello",
			Version: "1.0.0",
			Container: Container{
				Archive: "images/hello.tar",
				SHA256:  strings.Repeat("0", 64),
			},
		}},
	}
}

func TestCheckManifestAllowsUnsignedDefinitionOnly(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "schema/schema.dsl", strings.Join([]string{
		"object.enable: 1000 | message | 0 | 0 | 0",
		"object.field.enable: 1000 | 1 | title | 5 | 0 | 0",
		"link.enable: 1000 | 1 | reply | 0 | 0 | 1000 | 1000",
		"permission.role.enable: pkg:com.example.test:writer | 1000 | 0 | 0 | 1 | 0 | 0",
	}, "\n"))
	writeFile(t, root, "expressions/hello.expr", `{success: true, outputs: {message: "hello"}}`)

	m := minimalManifest()
	warnings, err := checkManifest(root, m, []byte(`{}`), checkOptions{SkipArtifacts: true})
	if err != nil {
		t.Fatalf("checkManifest: %v", err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "unsigned") {
		t.Fatalf("warnings = %v, want unsigned warning", warnings)
	}
}

func TestCheckManifestRejectsWrongObjectID(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "schema/schema.dsl", "object.enable: 8 | reserved | 0 | 0 | 0\n")
	writeFile(t, root, "expressions/hello.expr", "{}")

	_, err := checkManifest(root, minimalManifest(), nil, checkOptions{SkipArtifacts: true})
	if err == nil || !strings.Contains(err.Error(), "must be > 8") {
		t.Fatalf("err = %v, want object type >8 error", err)
	}
}

func TestValidateSchemaDirective(t *testing.T) {
	cases := []struct {
		line    string
		wantErr bool
	}{
		{"object.enable: 1000 | message | 0 | 0 | 0", false},
		{"object.field.enable: 1000 | 1 | title | 5 | 0 | 0", false},
		{"link.enable: 1000 | 1 | reply | 0 | 0 | 1000 | 1000", false},
		{"permission.role.enable: pkg:com.example.test:writer | 1000 | 0 | 0 | 1 | 0 | 0", false},
		{"permission.link.enable: pkg:com.example.test:writer | 42 | 0 | 0", false},
		{"object.enable: 8 | reserved | 0 | 0 | 0", true},
		{"link.enable: 6 | vote | 1 | 0 | 0 | 1000 | 1000", true},
		{"permission.role.enable: admin | 1000 | 0 | 0 | 1 | 0 | 0", true},
		{"permission.role.enable: pkg:com.example.test:writer | 1000 | 0 | 0 | 1", true},
		{"permission.link.enable: pkg:com.example.test:writer | 42", true},
		{"package.enable: com.example.test | Test | 1.0.0", true},
		{"microservice.enable: x | y | z", true},
	}
	for _, tc := range cases {
		err := validateSchemaDirective(tc.line)
		if (err != nil) != tc.wantErr {
			t.Errorf("validateSchemaDirective(%q) = %v, wantErr %v", tc.line, err, tc.wantErr)
		}
	}
}

func TestValidateRoleNamespace(t *testing.T) {
	ok := "permission.role.enable: pkg:com.example.test:writer | 1000 | 0 | 0 | 1 | 0 | 0"
	if err := validateRoleNamespace("com.example.test", ok); err != nil {
		t.Fatalf("valid role rejected: %v", err)
	}
	bad := "permission.role.enable: pkg:com.example.old:writer | 1000 | 0 | 0 | 1 | 0 | 0"
	if err := validateRoleNamespace("com.example.test", bad); err == nil {
		t.Fatal("role with a different package id accepted")
	}
}

func TestSafeJoinRejectsTraversal(t *testing.T) {
	for _, rel := range []string{"../secret", "/etc/passwd", `images\hello.tar`, ""} {
		if _, err := safeJoin("/tmp/root", rel); err == nil {
			t.Errorf("safeJoin(%q) accepted", rel)
		}
	}
	if _, err := safeJoin("/tmp/root", "images/hello.tar"); err != nil {
		t.Fatalf("valid path rejected: %v", err)
	}
}

func TestDeriveImageTag(t *testing.T) {
	cases := []struct {
		imageID string
		version string
		want    string
	}{
		{"example/hello:1.0.0", "1.1.0", "example/hello:1.1.0"},
		{"registry.example:5000/hello:1.0.0", "2.0.0", "registry.example:5000/hello:2.0.0"},
		{"", "1.0.0", ""},
	}
	for _, tc := range cases {
		ms := &Microservice{Container: Container{ImageID: tc.imageID}}
		if got := deriveImageTag(ms, tc.version); got != tc.want {
			t.Errorf("deriveImageTag(%q, %q) = %q, want %q", tc.imageID, tc.version, got, tc.want)
		}
	}
}
