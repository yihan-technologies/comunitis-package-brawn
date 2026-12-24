// Command pkgtool is the maintainer tool for a Comunitis package repository.
//
// It handles the operations that the server-side package fetcher expects from a
// package repository:
//
//	pkgtool init     generate .maintainer.key, write maintainerKey, sign
//	pkgtool sign     re-sign comunitis-package.json after any edit
//	pkgtool check    validate the manifest, schema, expressions and artifacts
//	pkgtool image    docker build + docker save + update the archive hash
//	pkgtool version  print or update the package/microservice version
//
// Run `pkgtool <command> -h` for command-specific flags. The server remains the
// authority for manifest parsing and dependency resolution; this tool catches
// local mistakes before a release is pushed.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "init":
		err = cmdInit(os.Args[2:])
	case "sign":
		err = cmdSign(os.Args[2:])
	case "check":
		err = cmdCheck(os.Args[2:])
	case "image":
		err = cmdImage(os.Args[2:])
	case "files":
		err = cmdFiles(os.Args[2:])
	case "version":
		err = cmdVersion(os.Args[2:])
	case "help", "-h", "--help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "pkgtool: unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "pkgtool: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `pkgtool — maintain a Comunitis package repository

Usage:
  pkgtool <command> [flags]

Commands:
  init      Generate .maintainer.key, write maintainerKey, and sign
  sign      Re-sign comunitis-package.json (run after every manifest edit)
  check     Validate manifest, schema, expressions, artifacts and signature
  image     Build the service image, save it, and update the manifest hash
  files     Refresh the signed file-hash map
  version   Print or update the package and microservice version

Common flags:
  -manifest string   manifest path (default "comunitis-package.json")

Examples:
  pkgtool init
  pkgtool image
  pkgtool sign
  pkgtool check --require-signature
  pkgtool version -set 1.1.0
`)
}

// cmdInit creates the maintainer key if needed, points the manifest at it, and
// signs the resulting bytes. It is safe to re-run: an existing key is reused
// unless -force is supplied.
func cmdInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	manifestPath := fs.String("manifest", "comunitis-package.json", "path to comunitis-package.json")
	keyPath := fs.String("key", ".maintainer.key", "path to the maintainer private key (gitignored)")
	signaturePath := fs.String("signature", "", "signature filename (default: manifest signatureFile or comunitis-package.sig)")
	force := fs.Bool("force", false, "replace an existing maintainer key")
	fs.Parse(args)

	m, pub, err := signManifest(*manifestPath, *keyPath, *signaturePath, true, *force)
	if err != nil {
		return err
	}
	fmt.Printf("maintainer key: %s (gitignored)\n", *keyPath)
	fmt.Printf("public key:     %s\n", pub)
	fmt.Printf("signed:         %s\n", m.SignatureFile)
	fmt.Println("next:           make image && make sign && make check")
	return nil
}

// cmdSign re-signs an existing manifest. Use this after editing the manifest,
// bumping a version, or rebuilding the image archive.
func cmdSign(args []string) error {
	fs := flag.NewFlagSet("sign", flag.ExitOnError)
	manifestPath := fs.String("manifest", "comunitis-package.json", "path to comunitis-package.json")
	keyPath := fs.String("key", ".maintainer.key", "path to the maintainer private key")
	signaturePath := fs.String("signature", "", "signature filename (default: manifest signatureFile)")
	force := fs.Bool("force", false, "replace a different maintainerKey in the manifest")
	fs.Parse(args)

	m, pub, err := signManifest(*manifestPath, *keyPath, *signaturePath, false, *force)
	if err != nil {
		return err
	}
	fmt.Printf("signed %s as %s\n", m.SignatureFile, pub)
	return nil
}

// cmdCheck validates the package without mutating it. CI uses
// --allow-unsigned --skip-artifacts for the template itself; releases use
// --require-signature --expect-version <tag>.
func cmdCheck(args []string) error {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	manifestPath := fs.String("manifest", "comunitis-package.json", "path to comunitis-package.json")
	allowUnsigned := fs.Bool("allow-unsigned", false, "do not require a signature (development/CI)")
	requireSignature := fs.Bool("require-signature", false, "fail when the signature is missing or invalid")
	requireFileHashes := fs.Bool("require-file-hashes", false, "fail when the signed files map is missing")
	skipArtifacts := fs.Bool("skip-artifacts", false, "skip archive existence and SHA-256 checks")
	expectVersion := fs.String("expect-version", "", "fail when the manifest version differs (for example a git tag)")
	fs.Parse(args)

	if *allowUnsigned && *requireSignature {
		return fmt.Errorf("--allow-unsigned and --require-signature are mutually exclusive")
	}

	m, raw, err := loadManifest(*manifestPath)
	if err != nil {
		return err
	}
	root := filepath.Dir(*manifestPath)
	opts := checkOptions{
		RequireSignature:  *requireSignature,
		RequireFileHashes: *requireFileHashes,
		SkipArtifacts:     *skipArtifacts,
		ExpectedVersion:   *expectVersion,
	}
	warnings, err := checkManifest(root, m, raw, opts)
	if err != nil {
		return err
	}
	for _, warning := range warnings {
		fmt.Fprintf(os.Stderr, "warning: %s\n", warning)
	}
	fmt.Printf("ok: %s %s — %d schema file(s), %d expression(s), %d microservice(s)\n",
		m.ID, m.Version, len(m.Schema), len(m.Expressions), len(m.Microservices))
	if *requireSignature && m.MaintainerKey != "" {
		fmt.Printf("signature: verified by %s\n", m.MaintainerKey)
	}
	return nil
}

// cmdImage builds the service image, saves it as a Docker archive, and records
// the archive path, digest and image tag in the manifest. The manifest changes,
// so the signature is now stale; the command prints that reminder.
func cmdImage(args []string) error {
	fs := flag.NewFlagSet("image", flag.ExitOnError)
	manifestPath := fs.String("manifest", "comunitis-package.json", "path to comunitis-package.json")
	service := fs.String("service", "", "microservice name (default: first entry)")
	tag := fs.String("tag", "", "image:tag (default: container.imageID with the manifest version)")
	out := fs.String("out", "", "archive path (default: container.archive or images/<service>.tar)")
	dockerfile := fs.String("dockerfile", filepath.Join("service", "Dockerfile"), "Dockerfile path relative to the repository root")
	contextDir := fs.String("context", ".", "docker build context relative to the repository root")
	platform := fs.String("platform", "", "optional docker --platform value, e.g. linux/amd64")
	fs.Parse(args)

	root := filepath.Dir(*manifestPath)
	m, builtTag, digest, err := buildAndSaveImage(root, *manifestPath, imageOptions{
		Service:    *service,
		Tag:        *tag,
		Out:        *out,
		Dockerfile: *dockerfile,
		Context:    *contextDir,
		Platform:   *platform,
	})
	if err != nil {
		return err
	}
	ms, err := findMicroservice(m, *service)
	if err != nil {
		return err
	}
	fmt.Printf("built:   %s\n", builtTag)
	fmt.Printf("archive: %s\n", ms.Container.Archive)
	fmt.Printf("sha256:  %s\n", digest)
	fmt.Println("manifest updated — run: make sign")
	return nil
}

// cmdFiles refreshes the manifest's signed files map. Run it after editing a
// schema, expression, or image archive and before signing a release.
func cmdFiles(args []string) error {
	fs := flag.NewFlagSet("files", flag.ExitOnError)
	manifestPath := fs.String("manifest", "comunitis-package.json", "path to comunitis-package.json")
	fs.Parse(args)

	m, _, err := loadManifest(*manifestPath)
	if err != nil {
		return err
	}
	changed, err := refreshFileHashes(filepath.Dir(*manifestPath), m)
	if err != nil {
		return err
	}
	if changed {
		if err := saveManifest(*manifestPath, m); err != nil {
			return err
		}
	}
	fmt.Printf("files: %d hash(es) recorded\n", len(m.Files))
	return nil
}

// cmdVersion prints or updates the package version. Updating also rewrites each
// microservice version and the image tag, keeping the release tag, manifest
// version and container reference aligned.
func cmdVersion(args []string) error {
	fs := flag.NewFlagSet("version", flag.ExitOnError)
	manifestPath := fs.String("manifest", "comunitis-package.json", "path to comunitis-package.json")
	set := fs.String("set", "", "new MAJOR.MINOR.PATCH version (omit to print the current version)")
	printOnly := fs.Bool("print", false, "print the current version")
	fs.Parse(args)

	m, _, err := loadManifest(*manifestPath)
	if err != nil {
		return err
	}
	if *set == "" {
		fmt.Println(m.Version)
		return nil
	}
	if !semverPattern.MatchString(*set) {
		return fmt.Errorf("invalid version %q: use MAJOR.MINOR.PATCH", *set)
	}
	m.Version = normalizeVersion(*set)
	for i := range m.Microservices {
		ms := &m.Microservices[i]
		ms.Version = m.Version
		if tag := deriveImageTag(ms, m.Version); tag != "" {
			ms.Container.ImageID = tag
		}
	}
	if err := saveManifest(*manifestPath, m); err != nil {
		return err
	}
	if *printOnly {
		fmt.Println(m.Version)
	} else {
		fmt.Printf("version set to %s — run: make image && make sign\n", m.Version)
	}
	return nil
}
