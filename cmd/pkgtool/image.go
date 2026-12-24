package main

// image.go builds the example microservice and writes a Docker image archive
// that the Comunitis package runtime can load.
//
// The server does not pull from a registry. It reads the archive path from
// comunitis-package.json with `git show <commit>:<path>`, verifies the SHA-256,
// and feeds the bytes to `docker load`. That is why the archive must be
// committed to the package repository and why the manifest hash must be updated
// after every build.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type imageOptions struct {
	Service    string // microservice name; empty means the first entry
	Tag        string // image:tag; empty derives it from imageID + manifest version
	Out        string // archive path; empty uses container.archive
	Dockerfile string // Dockerfile path relative to root
	Context    string // docker build context relative to root
	Platform   string // optional --platform value, e.g. linux/amd64
}

// buildAndSaveImage runs docker build and docker save, then records the
// resulting archive path, digest and image tag in the manifest. It does not
// sign: the caller must run `pkgtool sign` afterwards because the manifest bytes
// changed.
func buildAndSaveImage(root, manifestPath string, opts imageOptions) (*Manifest, string, string, error) {
	m, _, err := loadManifest(manifestPath)
	if err != nil {
		return nil, "", "", err
	}
	ms, err := findMicroservice(m, opts.Service)
	if err != nil {
		return nil, "", "", err
	}

	tag := opts.Tag
	if tag == "" {
		tag = deriveImageTag(ms, m.Version)
	}
	if tag == "" {
		return nil, "", "", fmt.Errorf("cannot derive an image tag: set container.imageID or pass -tag")
	}

	archiveRel := opts.Out
	if archiveRel == "" {
		archiveRel = ms.Container.Archive
	}
	if archiveRel == "" {
		archiveRel = filepath.Join("images", ms.Name+".tar")
	}
	archivePath := archiveRel
	if !filepath.IsAbs(archivePath) {
		archivePath = filepath.Join(root, archivePath)
	}
	if err := os.MkdirAll(filepath.Dir(archivePath), 0o755); err != nil {
		return nil, "", "", fmt.Errorf("create archive directory: %w", err)
	}

	dockerfile := opts.Dockerfile
	if dockerfile == "" {
		dockerfile = filepath.Join("service", "Dockerfile")
	}
	contextDir := opts.Context
	if contextDir == "" {
		contextDir = "."
	}

	// Docker images are Linux images even on a macOS/Windows host. Record the
	// actual container platform so the server refuses a wrong-architecture
	// replica instead of silently running one.
	platform := opts.Platform
	if platform == "" {
		platform = "linux/" + runtime.GOARCH
	}
	buildArgs := []string{"build", "-t", tag, "-f", dockerfile}
	if platform != "" {
		buildArgs = append(buildArgs, "--platform", platform)
	}
	buildArgs = append(buildArgs, contextDir)
	if err := runDocker(root, buildArgs...); err != nil {
		return nil, "", "", fmt.Errorf("docker build: %w", err)
	}
	if err := runDocker(root, "save", "-o", archivePath, tag); err != nil {
		return nil, "", "", fmt.Errorf("docker save: %w", err)
	}

	digest, err := fileSHA256(archivePath)
	if err != nil {
		return nil, "", "", fmt.Errorf("hash archive: %w", err)
	}

	// Store repository-relative paths in the manifest; the Git fetcher always
	// resolves them from the repository root.
	relForManifest := archiveRel
	if filepath.IsAbs(relForManifest) {
		relForManifest, err = filepath.Rel(root, archivePath)
		if err != nil {
			return nil, "", "", fmt.Errorf("make archive path relative: %w", err)
		}
	}
	ms.Container.Archive = filepath.ToSlash(relForManifest)
	ms.Container.SHA256 = digest
	ms.Container.ImageID = tag
	ms.Container.Platform = platform
	if err := saveManifest(manifestPath, m); err != nil {
		return nil, "", "", err
	}
	return m, tag, digest, nil
}

// findMicroservice resolves the service name. A single-service package can omit
// -service; a multi-service package must name one.
func findMicroservice(m *Manifest, name string) (*Microservice, error) {
	if len(m.Microservices) == 0 {
		return nil, fmt.Errorf("manifest has no microservices")
	}
	if name == "" {
		return &m.Microservices[0], nil
	}
	for i := range m.Microservices {
		if m.Microservices[i].Name == name {
			return &m.Microservices[i], nil
		}
	}
	return nil, fmt.Errorf("microservice %q not found in manifest", name)
}

// deriveImageTag keeps the repository part of imageID and replaces its tag with
// the package version. A colon inside a registry host:port is ignored by
// checking that the last colon comes after the last slash.
func deriveImageTag(ms *Microservice, version string) string {
	if ms.Container.ImageID == "" {
		return ""
	}
	ref := ms.Container.ImageID
	lastSlash := strings.LastIndex(ref, "/")
	if colon := strings.LastIndex(ref, ":"); colon > lastSlash {
		ref = ref[:colon]
	}
	return ref + ":" + version
}

// runDocker executes a Docker CLI command from the repository root so relative
// Dockerfile/context paths behave the same for every caller.
func runDocker(root string, args ...string) error {
	cmd := exec.Command("docker", args...)
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}
