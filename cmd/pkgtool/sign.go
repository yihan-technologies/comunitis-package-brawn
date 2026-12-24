package main

// sign.go implements the maintainer-key lifecycle.
//
// A package is signed with a plain Ed25519 key. The public half is written to
// comunitis-package.json as base58; the private half stays in .maintainer.key
// (mode 0600, gitignored). The signature is the raw 64-byte Ed25519 signature
// over the exact bytes of comunitis-package.json — not a base64 or JSON wrapper.
//
// The server verifies that byte-for-byte with packages.VerifyManifest, so any
// reformat of the manifest invalidates the signature. Always run `make sign`
// after generating, hashing an image, or bumping a version.

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mr-tron/base58"
)

// maintainerKeyFile is the on-disk private-key document. It intentionally uses
// the same shape as the server's package identity file: base64 raw Ed25519
// private key plus the base58 public key.
type maintainerKeyFile struct {
	PrivateKey string `json:"privateKey"`
	PublicKey  string `json:"publicKey"`
}

// loadKeyFile reads .maintainer.key and returns the decoded private key. The
// public field is checked against the private key so a half-edited key file
// cannot silently publish the wrong maintainer identity.
func loadKeyFile(path string) (*maintainerKeyFile, ed25519.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read maintainer key %s: %w", path, err)
	}
	var kf maintainerKeyFile
	if err := json.Unmarshal(raw, &kf); err != nil {
		return nil, nil, fmt.Errorf("parse maintainer key %s: %w", path, err)
	}
	privRaw, err := base64.StdEncoding.DecodeString(kf.PrivateKey)
	if err != nil {
		return nil, nil, fmt.Errorf("maintainer key privateKey is not base64: %w", err)
	}
	if len(privRaw) != ed25519.PrivateKeySize {
		return nil, nil, fmt.Errorf("maintainer key privateKey must be %d bytes, got %d", ed25519.PrivateKeySize, len(privRaw))
	}
	priv := ed25519.PrivateKey(privRaw)
	derived := base58.Encode(priv.Public().(ed25519.PublicKey))
	if kf.PublicKey != "" && kf.PublicKey != derived {
		return nil, nil, fmt.Errorf("maintainer key publicKey %s does not match private key %s", kf.PublicKey, derived)
	}
	kf.PublicKey = derived
	return &kf, priv, nil
}

// createKeyFile generates a new Ed25519 keypair and writes it with 0600
// permissions. A maintainer key is a release signing secret: never commit it.
func createKeyFile(path string) (*maintainerKeyFile, ed25519.PrivateKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("generate Ed25519 key: %w", err)
	}
	kf := &maintainerKeyFile{
		PrivateKey: base64.StdEncoding.EncodeToString(priv),
		PublicKey:  base58.Encode(pub),
	}
	if err := writeKeyFile(path, kf); err != nil {
		return nil, nil, err
	}
	return kf, priv, nil
}

// writeKeyFile writes the key document atomically enough for a developer tool:
// create the directory, write the JSON, and set 0600. The private key is not
// encrypted; protecting the file is the operator's responsibility.
func writeKeyFile(path string, kf *maintainerKeyFile) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create key directory: %w", err)
	}
	raw, err := json.MarshalIndent(kf, "", "  ")
	if err != nil {
		return fmt.Errorf("encode maintainer key: %w", err)
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return fmt.Errorf("write maintainer key: %w", err)
	}
	return nil
}

// loadOrCreateKey returns the existing key unless force is set, in which case
// it replaces the key and prints the new public key.
func loadOrCreateKey(path string, force bool) (*maintainerKeyFile, ed25519.PrivateKey, error) {
	if !force {
		if _, err := os.Stat(path); err == nil {
			return loadKeyFile(path)
		} else if !os.IsNotExist(err) {
			return nil, nil, fmt.Errorf("stat maintainer key: %w", err)
		}
	}
	return createKeyFile(path)
}

// signBytes signs the exact manifest bytes. The server's verifier uses
// ed25519.Verify over the same slice, so no hashing or canonicalisation is
// applied here.
func signBytes(raw []byte, priv ed25519.PrivateKey) []byte {
	return ed25519.Sign(priv, raw)
}

// signManifest is the shared implementation for `pkgtool init` and
// `pkgtool sign`:
//
//  1. load (or create) the maintainer key,
//  2. point the manifest at that public key and the signature file,
//  3. re-read the manifest bytes after any edit,
//  4. write the raw signature.
//
// It returns the parsed manifest and the public key so callers can print a
// useful summary.
func signManifest(manifestPath, keyPath, signaturePath string, create, force bool) (*Manifest, string, error) {
	var (
		kf   *maintainerKeyFile
		priv ed25519.PrivateKey
		err  error
	)
	if create {
		kf, priv, err = loadOrCreateKey(keyPath, force)
	} else {
		kf, priv, err = loadKeyFile(keyPath)
	}
	if err != nil {
		return nil, "", err
	}

	m, _, err := loadManifest(manifestPath)
	if err != nil {
		return nil, "", err
	}
	if m.MaintainerKey != "" && m.MaintainerKey != kf.PublicKey && !force {
		return nil, "", fmt.Errorf("manifest maintainerKey %s does not match key %s; pass -force to replace it", m.MaintainerKey, kf.PublicKey)
	}
	if signaturePath == "" {
		signaturePath = m.SignatureFile
	}
	if signaturePath == "" {
		signaturePath = defaultSignatureFile
	}

	changed := false
	if m.MaintainerKey != kf.PublicKey {
		m.MaintainerKey = kf.PublicKey
		changed = true
	}
	if m.SignatureFile != signaturePath {
		m.SignatureFile = signaturePath
		changed = true
	}
	// Bind the signature to the current schema/expression/archive bytes. Missing
	// files (for example the image before `make image`) are simply omitted; the
	// server's strict mode and `make check` catch that later.
	filesChanged, err := refreshFileHashes(filepath.Dir(manifestPath), m)
	if err != nil {
		return nil, "", err
	}
	changed = changed || filesChanged
	if changed {
		if err := saveManifest(manifestPath, m); err != nil {
			return nil, "", err
		}
	}

	// Re-read after saving: the signature must cover the bytes that will be
	// committed, not the in-memory struct.
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, "", fmt.Errorf("read manifest for signing: %w", err)
	}
	sig := signBytes(raw, priv)

	sigPath, err := safeJoin(filepath.Dir(manifestPath), signaturePath)
	if err != nil {
		return nil, "", fmt.Errorf("signatureFile: %w", err)
	}
	if err := os.WriteFile(sigPath, sig, 0o644); err != nil {
		return nil, "", fmt.Errorf("write signature: %w", err)
	}
	return m, kf.PublicKey, nil
}
