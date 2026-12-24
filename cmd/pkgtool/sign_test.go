package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSignAndVerifyManifest(t *testing.T) {
	root := t.TempDir()
	manifestPath := filepath.Join(root, "comunitis-package.json")
	keyPath := filepath.Join(root, ".maintainer.key")
	sigPath := filepath.Join(root, "comunitis-package.sig")

	writeFile(t, root, "schema/schema.dsl", "object.enable: 1000 | message | 0 | 0 | 0\n")
	writeFile(t, root, "expressions/hello.expr", `{success: true, outputs: {message: "hello"}}`)

	m := minimalManifest()
	if err := saveManifest(manifestPath, m); err != nil {
		t.Fatal(err)
	}
	if _, pub, err := signManifest(manifestPath, keyPath, "comunitis-package.sig", true, false); err != nil {
		t.Fatalf("signManifest: %v", err)
	} else if pub == "" {
		t.Fatal("empty public key")
	}

	// A key file is written 0600.
	info, err := os.Stat(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("key mode = %o, want 0600", info.Mode().Perm())
	}

	loaded, raw, err := loadManifest(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := checkManifest(root, loaded, raw, checkOptions{RequireSignature: true, SkipArtifacts: true}); err != nil {
		t.Fatalf("signed manifest rejected: %v", err)
	}

	// Any byte change invalidates the signature.
	tampered := append(append([]byte{}, raw...), '\n')
	if _, err := checkManifest(root, loaded, tampered, checkOptions{RequireSignature: true, SkipArtifacts: true}); err == nil {
		t.Fatal("tampered manifest accepted")
	}

	if _, err := os.Stat(sigPath); err != nil {
		t.Fatalf("signature file: %v", err)
	}
}

func TestSignRejectsDifferentMaintainerKey(t *testing.T) {
	root := t.TempDir()
	manifestPath := filepath.Join(root, "comunitis-package.json")
	keyPath := filepath.Join(root, ".maintainer.key")

	m := minimalManifest()
	m.MaintainerKey = strings.Repeat("1", 32) // valid base58, wrong key
	if err := saveManifest(manifestPath, m); err != nil {
		t.Fatal(err)
	}
	if _, _, err := signManifest(manifestPath, keyPath, "comunitis-package.sig", true, false); err == nil {
		t.Fatal("expected maintainerKey mismatch")
	}
}
