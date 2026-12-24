package main

// manifest.go contains the on-disk shape of comunitis-package.json and the
// local validator used by `pkgtool check`.
//
// The server is still the authority: PACKAGE_FETCH re-parses the manifest with
// comunitis/packages.Manifest.Validate and verifies the Ed25519 signature before
// it builds a package block. This file deliberately mirrors the parts a package
// author can get wrong locally (IDs, paths, hashes, duplicate keys) so failures
// happen before a release is pushed.

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/mr-tron/base58"
)

const (
	// maxExpressionBody matches maxPackageExpressionBody in
	// comunitis/db/run_root_package.go. The server embeds the body as base64 in
	// a package.expression.enable directive, so an oversized body is rejected
	// during PACKAGE_APPLY.
	maxExpressionBody = 256 * 1024

	// defaultSignatureFile is the conventional signature filename. It is only a
	// default: the manifest's signatureFile field is authoritative.
	defaultSignatureFile = "comunitis-package.sig"
)

var (
	// packageIDPattern is the same pattern enforced by the server: lowercase
	// ASCII, digits, dots, underscores and hyphens, starting with a letter or
	// digit. Example: com.example.hello.
	packageIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

	// semverPattern is intentionally strict enough for the release workflow:
	// MAJOR.MINOR.PATCH with optional pre-release/build suffixes. The server
	// uses golang.org/x/mod/semver, which accepts the same core forms.
	semverPattern = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$`)

	// sha256Pattern catches placeholder or truncated hashes before the server
	// compares the value with the bytes fetched from Git.
	sha256Pattern = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
)

// Manifest is the root comunitis-package.json payload. The signature is stored
// in a separate file so the signed bytes are exactly the file bytes on disk.
//
// Keep these json tags byte-compatible with comunitis/packages/manifest.go:
// the server unmarshals the same document.
type Manifest struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Version       string         `json:"version"`
	MaintainerKey string         `json:"maintainerKey,omitempty"`
	Schema        []string       `json:"schema,omitempty"`
	Expressions   []Expression   `json:"expressions,omitempty"`
	Microservices []Microservice `json:"microservices,omitempty"`
	Dependencies  []Dependency   `json:"dependencies,omitempty"`
	Conflicts     []string       `json:"conflicts,omitempty"`
	SignatureFile string         `json:"signatureFile,omitempty"`
	// Files binds every referenced schema file, expression bodyFile and
	// container archive to a SHA-256 digest. The signature covers this map, so
	// a rewritten repository cannot swap bytes behind a valid manifest.
	Files map[string]string `json:"files,omitempty"`
}

// Expression declares a server-side expr-lang program. Body or BodyFile is
// required; BodyFile is read from the same Git commit as the manifest.
type Expression struct {
	Key      string   `json:"key"`
	Function string   `json:"function,omitempty"`
	Category uint8    `json:"category"`
	Vari     string   `json:"vari,omitempty"`
	Index    int      `json:"index"`
	Version  uint16   `json:"version"`
	Inputs   []string `json:"inputs,omitempty"`
	Outputs  []string `json:"outputs,omitempty"`
	BodyFile string   `json:"bodyFile,omitempty"`
	Body     string   `json:"body,omitempty"`
}

// Microservice describes a container the server should place and run. Only the
// fields the current runtime actually consumes are required; the rest are
// preserved for forward compatibility.
type Microservice struct {
	Name      string        `json:"name"`
	Version   string        `json:"version"`
	Container Container     `json:"container"`
	Ports     []Port        `json:"ports,omitempty"`
	Replicas  int           `json:"replicas,omitempty"`
	Config    []ConfigField `json:"config,omitempty"`
}

// Container identifies the prebuilt Docker image archive committed to the
// repository. The runtime loads it with `docker load`; it is not a registry
// reference.
type Container struct {
	Archive string `json:"archive"`
	SHA256  string `json:"sha256"`
	ImageID string `json:"imageID,omitempty"`
	// Platform pins the archive to a GOOS/GOARCH pair such as "linux/amd64".
	Platform string `json:"platform,omitempty"`
	User     string `json:"user,omitempty"`
	// ReadOnlyRootfs defaults to true. A pointer distinguishes "not set" from
	// an explicit false; the template should not weaken the default.
	ReadOnlyRootfs *bool       `json:"readOnlyRootfs,omitempty"`
	Network        string      `json:"network,omitempty"`
	Resources      Resources   `json:"resources,omitempty"`
	Healthcheck    Healthcheck `json:"healthcheck,omitempty"`
	Args           []string    `json:"args,omitempty"`
}

type Resources struct {
	CPUs     string `json:"cpus,omitempty"`
	MemoryMB int    `json:"memoryMB,omitempty"`
	Pids     int    `json:"pids,omitempty"`
}

type Healthcheck struct {
	Command            []string `json:"command,omitempty"`
	IntervalSeconds    int      `json:"intervalSeconds,omitempty"`
	TimeoutSeconds     int      `json:"timeoutSeconds,omitempty"`
	Retries            int      `json:"retries,omitempty"`
	StartPeriodSeconds int      `json:"startPeriodSeconds,omitempty"`
}

type Port struct {
	Name      string `json:"name"`
	Container int    `json:"container"`
	Protocol  string `json:"protocol"`
	// HostPort is opt-in. Zero means "do not publish"; the runtime never picks
	// a host port on its own.
	HostPort int `json:"hostPort,omitempty"`
	// HostIP defaults to 127.0.0.1 when HostPort is set.
	HostIP string `json:"hostIP,omitempty"`
}

type ConfigField struct {
	Key      string `json:"key"`
	Type     string `json:"type"`
	Default  string `json:"default,omitempty"`
	Required bool   `json:"required,omitempty"`
	Secret   bool   `json:"secret,omitempty"`
}

type Dependency struct {
	ID       string `json:"id"`
	Version  string `json:"version,omitempty"`
	Repo     string `json:"repo,omitempty"`
	Optional bool   `json:"optional,omitempty"`
}

// checkOptions controls how strict local validation is.
type checkOptions struct {
	RequireSignature  bool
	RequireFileHashes bool
	SkipArtifacts     bool
	ExpectedVersion   string
}

// loadManifest reads and parses a manifest. It returns both the parsed struct
// and the exact file bytes because signing and verification must operate on the
// bytes, never on a re-marshalled JSON document.
func loadManifest(path string) (*Manifest, []byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read manifest: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, nil, fmt.Errorf("parse manifest: %w", err)
	}
	return &m, raw, nil
}

// saveManifest writes a stable, human-readable JSON representation. Callers
// must re-sign after calling it; the signature covers the exact new bytes.
func saveManifest(path string, m *Manifest) error {
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("encode manifest: %w", err)
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	return nil
}

// validateBasic mirrors the cheap structural checks from the server's
// Manifest.Validate. File and hash checks live in checkManifest because they
// need the repository root.
func (m *Manifest) validateBasic() error {
	if !packageIDPattern.MatchString(m.ID) {
		return fmt.Errorf("invalid package id %q: use lowercase letters, digits, dots, underscores or hyphens", m.ID)
	}
	if strings.TrimSpace(m.Name) == "" {
		return fmt.Errorf("package name is required")
	}
	if !semverPattern.MatchString(m.Version) {
		return fmt.Errorf("invalid version %q: use MAJOR.MINOR.PATCH", m.Version)
	}
	if m.MaintainerKey != "" {
		if _, err := decodeBase58PubKey(m.MaintainerKey); err != nil {
			return fmt.Errorf("invalid maintainerKey: %w", err)
		}
	}
	for name, digest := range m.Files {
		if !validRelativePath(name) {
			return fmt.Errorf("invalid files path %q", name)
		}
		if !sha256Pattern.MatchString(digest) {
			return fmt.Errorf("files[%q] must be a 64-character SHA-256 hex digest", name)
		}
	}

	exprKeys := make(map[string]struct{}, len(m.Expressions))
	for _, e := range m.Expressions {
		if e.Key == "" {
			return fmt.Errorf("expression key is required")
		}
		if _, dup := exprKeys[e.Key]; dup {
			return fmt.Errorf("duplicate expression %q", e.Key)
		}
		exprKeys[e.Key] = struct{}{}
		if e.Category < 1 || e.Category > 4 {
			return fmt.Errorf("expression %q has invalid category %d (want 1-4)", e.Key, e.Category)
		}
		if e.Body == "" && e.BodyFile == "" {
			return fmt.Errorf("expression %q needs body or bodyFile", e.Key)
		}
		if e.Body != "" && e.BodyFile != "" {
			return fmt.Errorf("expression %q sets both body and bodyFile; choose one", e.Key)
		}
		if e.Index < 0 {
			return fmt.Errorf("expression %q has negative index", e.Key)
		}
	}

	msNames := make(map[string]struct{}, len(m.Microservices))
	for _, ms := range m.Microservices {
		if ms.Name == "" {
			return fmt.Errorf("microservice name is required")
		}
		if _, dup := msNames[ms.Name]; dup {
			return fmt.Errorf("duplicate microservice %q", ms.Name)
		}
		msNames[ms.Name] = struct{}{}
		if ms.Version == "" {
			return fmt.Errorf("microservice %q version is required", ms.Name)
		}
		if ms.Container.Archive == "" {
			return fmt.Errorf("microservice %q container archive is required", ms.Name)
		}
		if !sha256Pattern.MatchString(ms.Container.SHA256) {
			return fmt.Errorf("microservice %q container sha256 must be 64 hex characters", ms.Name)
		}
		if platform := ms.Container.Platform; platform != "" && strings.Count(platform, "/") != 1 {
			return fmt.Errorf("microservice %q container platform %q must be GOOS/GOARCH", ms.Name, platform)
		}
		if network := ms.Container.Network; network != "" && network != "bridge" && network != "host" {
			return fmt.Errorf("microservice %q network %q must be bridge or host", ms.Name, network)
		}
		if ms.Replicas < 0 {
			return fmt.Errorf("microservice %q has negative replicas", ms.Name)
		}
		for _, p := range ms.Ports {
			if p.Container < 1 || p.Container > 65535 {
				return fmt.Errorf("microservice %q port %d out of range", ms.Name, p.Container)
			}
			switch p.Protocol {
			case "", "tcp", "udp":
			default:
				return fmt.Errorf("microservice %q port %q has invalid protocol %q", ms.Name, p.Name, p.Protocol)
			}
		}
		cfgKeys := make(map[string]struct{}, len(ms.Config))
		for _, c := range ms.Config {
			if c.Key == "" {
				return fmt.Errorf("microservice %q config key is required", ms.Name)
			}
			if _, dup := cfgKeys[c.Key]; dup {
				return fmt.Errorf("microservice %q duplicate config key %q", ms.Name, c.Key)
			}
			cfgKeys[c.Key] = struct{}{}
		}
	}

	depIDs := make(map[string]struct{}, len(m.Dependencies))
	for _, d := range m.Dependencies {
		if d.ID == "" {
			return fmt.Errorf("dependency id is required")
		}
		if d.ID == m.ID {
			return fmt.Errorf("package %s cannot depend on itself", m.ID)
		}
		if _, dup := depIDs[d.ID]; dup {
			return fmt.Errorf("duplicate dependency %q", d.ID)
		}
		depIDs[d.ID] = struct{}{}
		if d.Repo != "" && !strings.HasPrefix(d.Repo, "https://") {
			return fmt.Errorf("dependency %s repo must use https://", d.ID)
		}
	}
	for _, c := range m.Conflicts {
		if c == m.ID {
			return fmt.Errorf("package %s cannot conflict with itself", m.ID)
		}
	}
	return nil
}

// checkManifest runs the full local verification. Warnings are non-fatal notes
// (for example an intentionally unsigned development checkout).
func checkManifest(root string, m *Manifest, raw []byte, opts checkOptions) ([]string, error) {
	if err := m.validateBasic(); err != nil {
		return nil, err
	}
	if opts.ExpectedVersion != "" && normalizeVersion(m.Version) != normalizeVersion(opts.ExpectedVersion) {
		return nil, fmt.Errorf("manifest version %s does not match expected %s", m.Version, opts.ExpectedVersion)
	}
	if err := checkSchemaFiles(root, m); err != nil {
		return nil, err
	}
	if err := checkExpressions(root, m); err != nil {
		return nil, err
	}
	if err := checkMicroservices(root, m, opts); err != nil {
		return nil, err
	}
	if err := checkFileHashes(root, m, opts); err != nil {
		return nil, err
	}
	warning, err := checkSignature(root, raw, m, opts)
	if err != nil {
		return nil, err
	}
	if warning != "" {
		return []string{warning}, nil
	}
	return nil, nil
}

// checkSchemaFiles reads every schema file listed in the manifest and mirrors
// the directive allow-list enforced by validatePackageBlock in
// comunitis/db/p2p_entry_package.go.
func checkSchemaFiles(root string, m *Manifest) error {
	for _, rel := range m.Schema {
		path, err := safeJoin(root, rel)
		if err != nil {
			return fmt.Errorf("schema %q: %w", rel, err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("schema %q: %w", rel, err)
		}
		lines := strings.Split(string(raw), "\n")
		for i, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if err := validateSchemaDirective(line); err != nil {
				return fmt.Errorf("schema %s:%d: %w", rel, i+1, err)
			}
			if err := validateRoleNamespace(m.ID, line); err != nil {
				return fmt.Errorf("schema %s:%d: %w", rel, i+1, err)
			}
		}
	}
	return nil
}

// validateSchemaDirective accepts only directives a package may own. The server
// rejects server/permission-reserved directives before it appends the block.
func validateSchemaDirective(line string) error {
	i := strings.Index(line, ":")
	if i < 0 {
		return fmt.Errorf("missing ': ' separator in %q", line)
	}
	key := strings.TrimSpace(line[:i])
	vals := splitPackageValues(line[i+1:])

	switch {
	case strings.HasPrefix(key, "package."):
		return fmt.Errorf("%s is generated by the server; do not list it in schema", key)

	case key == "object.enable" || key == "object.disable" || key == "object.deletable",
		key == "object.field.enable" || key == "object.field.disable",
		key == "object.field.validation.enable" || key == "object.field.validation.disable":
		if len(vals) < 1 {
			return fmt.Errorf("%s: missing object type id", key)
		}
		id, err := strconv.ParseUint(vals[0], 10, 16)
		if err != nil || id <= 8 {
			return fmt.Errorf("%s: package object types must be > 8", key)
		}

	case key == "link.enable" || key == "link.disable" || key == "link.deletable",
		key == "link.field.enable" || key == "link.field.disable":
		if len(vals) < 1 {
			return fmt.Errorf("%s: missing link type id", key)
		}
		id, err := strconv.ParseUint(vals[0], 10, 16)
		if err != nil || id <= 7 || id == 6 {
			return fmt.Errorf("%s: package link types must be > 7 and must not be 6", key)
		}

	case key == "permission.role.enable" || key == "permission.role.disable":
		// role | objectTypeID | objectID | fieldID | permissionType | start | end
		if len(vals) != 7 {
			return fmt.Errorf("%s: want 7 fields (role | type | obj | field | permission | start | end)", key)
		}
		if !strings.HasPrefix(vals[0], "pkg:") {
			return fmt.Errorf("%s: package roles must be namespaced with pkg:", key)
		}
		id, err := strconv.ParseUint(vals[1], 10, 16)
		if err != nil || id <= 8 {
			return fmt.Errorf("%s: package role object types must be > 8", key)
		}

	case key == "permission.link.enable" || key == "permission.link.disable":
		// role | accountID | start | end
		if len(vals) != 4 {
			return fmt.Errorf("%s: want 4 fields (role | accountID | start | end)", key)
		}
		if !strings.HasPrefix(vals[0], "pkg:") {
			return fmt.Errorf("%s: package roles must be namespaced with pkg:", key)
		}

	default:
		return fmt.Errorf("directive %q is not allowed in a package schema", key)
	}
	return nil
}

// validateRoleNamespace catches a renamed package id that was only updated in
// the manifest. The server tags package-owned roles by their pkg:<id>: prefix;
// a role with the old id would be created but never associated with the package.
func validateRoleNamespace(pkgID, line string) error {
	i := strings.Index(line, ":")
	if i < 0 {
		return nil // validateSchemaDirective reports the missing separator
	}
	key := strings.TrimSpace(line[:i])
	if !strings.HasPrefix(key, "permission.") {
		return nil
	}
	vals := splitPackageValues(line[i+1:])
	if len(vals) == 0 || vals[0] == "" {
		return nil // validateSchemaDirective reports the missing role
	}
	want := "pkg:" + pkgID + ":"
	if !strings.HasPrefix(vals[0], want) {
		return fmt.Errorf("%s role %q must start with %q (package id and schema disagree)", key, vals[0], want)
	}
	return nil
}

// checkExpressions verifies that inline/bodyFile bodies exist, are non-empty,
// and stay under the server's 256 KiB limit.
func checkExpressions(root string, m *Manifest) error {
	for _, e := range m.Expressions {
		if e.Body != "" {
			if len(e.Body) > maxExpressionBody {
				return fmt.Errorf("expression %q body exceeds %d bytes", e.Key, maxExpressionBody)
			}
			continue
		}
		path, err := safeJoin(root, e.BodyFile)
		if err != nil {
			return fmt.Errorf("expression %q bodyFile: %w", e.Key, err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("expression %q bodyFile: %w", e.Key, err)
		}
		if len(raw) == 0 {
			return fmt.Errorf("expression %q bodyFile is empty", e.Key)
		}
		if len(raw) > maxExpressionBody {
			return fmt.Errorf("expression %q bodyFile exceeds %d bytes", e.Key, maxExpressionBody)
		}
	}
	return nil
}

// checkMicroservices verifies that each image archive is present and matches
// its declared digest. --skip-artifacts exists for CI and for definition-only
// checkouts where the archive has not been built yet.
func checkMicroservices(root string, m *Manifest, opts checkOptions) error {
	for _, ms := range m.Microservices {
		if opts.SkipArtifacts {
			continue
		}
		path, err := safeJoin(root, ms.Container.Archive)
		if err != nil {
			return fmt.Errorf("microservice %q archive: %w", ms.Name, err)
		}
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("microservice %q archive %q is missing; run make image", ms.Name, ms.Container.Archive)
		}
		got, err := fileSHA256(path)
		if err != nil {
			return fmt.Errorf("microservice %q archive: %w", ms.Name, err)
		}
		if !strings.EqualFold(got, ms.Container.SHA256) {
			return fmt.Errorf("microservice %q archive hash mismatch: have %s, manifest says %s", ms.Name, got, ms.Container.SHA256)
		}
	}
	return nil
}

// referencedFiles returns every repository-relative file the manifest expects
// the server to read. The signature covers the hashes of these files, so they
// must be refreshed whenever the manifest or an artifact changes.
func referencedFiles(m *Manifest) []string {
	out := make([]string, 0, len(m.Schema)+len(m.Expressions)+len(m.Microservices))
	out = append(out, m.Schema...)
	for _, e := range m.Expressions {
		if e.Body == "" && e.BodyFile != "" {
			out = append(out, e.BodyFile)
		}
	}
	for _, ms := range m.Microservices {
		if ms.Container.Archive != "" {
			out = append(out, ms.Container.Archive)
		}
	}
	return out
}

// refreshFileHashes rebuilds m.Files from the current bytes on disk. Missing
// files are skipped so `make init` can sign a definition before the image
// archive exists; `check --require-file-hashes` catches the gap later.
func refreshFileHashes(root string, m *Manifest) (bool, error) {
	files := map[string]string{}
	for _, rel := range referencedFiles(m) {
		path, err := safeJoin(root, rel)
		if err != nil {
			return false, fmt.Errorf("file %q: %w", rel, err)
		}
		digest, err := fileSHA256(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return false, fmt.Errorf("hash %q: %w", rel, err)
		}
		files[rel] = digest
	}
	if len(files) == 0 && len(m.Files) == 0 {
		return false, nil
	}
	// Compare maps so repeated runs do not rewrite the manifest.
	if len(files) == len(m.Files) {
		same := true
		for k, v := range files {
			if m.Files[k] != v {
				same = false
				break
			}
		}
		if same {
			return false, nil
		}
	}
	m.Files = files
	return true, nil
}

// checkFileHashes enforces the files map. With a non-empty map every referenced
// file must be listed and match; --require-file-hashes additionally rejects an
// empty map. The container archive is skipped under --skip-artifacts.
func checkFileHashes(root string, m *Manifest, opts checkOptions) error {
	if len(m.Files) == 0 {
		if opts.RequireFileHashes {
			return fmt.Errorf("manifest has no files map; run make files")
		}
		return nil
	}
	for _, rel := range referencedFiles(m) {
		if opts.SkipArtifacts && isArchivePath(m, rel) {
			continue
		}
		path, err := safeJoin(root, rel)
		if err != nil {
			return fmt.Errorf("file %q: %w", rel, err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("file %q: %w", rel, err)
		}
		want, ok := m.Files[rel]
		if !ok {
			return fmt.Errorf("file %q is not listed in files; run make files", rel)
		}
		sum := sha256.Sum256(raw)
		got := hex.EncodeToString(sum[:])
		if !strings.EqualFold(got, want) {
			return fmt.Errorf("file %q hash mismatch: have %s, manifest says %s", rel, got, want)
		}
	}
	return nil
}

func isArchivePath(m *Manifest, rel string) bool {
	for _, ms := range m.Microservices {
		if ms.Container.Archive == rel {
			return true
		}
	}
	return false
}

// checkSignature verifies the raw Ed25519 signature over the exact manifest
// bytes. An unsigned checkout is allowed unless --require-signature is set.
func checkSignature(root string, raw []byte, m *Manifest, opts checkOptions) (string, error) {
	if m.MaintainerKey == "" {
		if opts.RequireSignature {
			return "", fmt.Errorf("package is unsigned: maintainerKey is empty (run make init)")
		}
		return "package is unsigned (run make init before releasing)", nil
	}
	if m.SignatureFile == "" {
		if opts.RequireSignature {
			return "", fmt.Errorf("package is unsigned: signatureFile is empty (run make sign)")
		}
		return "maintainerKey is set but signatureFile is empty (run make sign)", nil
	}

	path, err := safeJoin(root, m.SignatureFile)
	if err != nil {
		return "", fmt.Errorf("signatureFile: %w", err)
	}
	sig, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if opts.RequireSignature {
				return "", fmt.Errorf("signature %q is missing (run make sign)", m.SignatureFile)
			}
			return "signature file is missing (run make sign)", nil
		}
		return "", fmt.Errorf("read signature: %w", err)
	}
	if len(sig) != ed25519.SignatureSize {
		return "", fmt.Errorf("signature %q must be %d bytes, got %d", m.SignatureFile, ed25519.SignatureSize, len(sig))
	}
	pub, err := decodeBase58PubKey(m.MaintainerKey)
	if err != nil {
		return "", fmt.Errorf("maintainerKey: %w", err)
	}
	if !ed25519.Verify(pub, raw, sig) {
		return "", fmt.Errorf("signature does not match comunitis-package.json; re-run make sign after editing the manifest")
	}
	return "", nil
}

// validRelativePath keeps manifest file references inside the repository.
func validRelativePath(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "\\") {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

// safeJoin resolves a repository-relative path and refuses absolute paths and
// traversal. The server reads these paths with `git show <commit>:<path>`, so a
// path outside the repository is always a mistake.
func safeJoin(root, rel string) (string, error) {
	if strings.TrimSpace(rel) == "" {
		return "", fmt.Errorf("empty path")
	}
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("absolute paths are not allowed: %s", rel)
	}
	if strings.Contains(rel, "\\") {
		return "", fmt.Errorf("backslashes are not allowed: %s", rel)
	}
	clean := filepath.Clean(rel)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes the repository: %s", rel)
	}
	return filepath.Join(root, clean), nil
}

// splitPackageValues mirrors the server's splitPackageValues: the DSL separator
// is ` | `, but the server tolerates any spacing around the pipe.
func splitPackageValues(value string) []string {
	parts := strings.Split(value, "|")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}

func fileSHA256(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func decodeBase58PubKey(value string) (ed25519.PublicKey, error) {
	raw, err := base58.Decode(strings.TrimSpace(value))
	if err != nil {
		return nil, err
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public key must be %d bytes, got %d", ed25519.PublicKeySize, len(raw))
	}
	return ed25519.PublicKey(raw), nil
}

func normalizeVersion(value string) string {
	return strings.TrimPrefix(strings.TrimSpace(value), "v")
}
