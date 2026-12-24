# Brawn Comunitis package — maintainer commands.
#
# Any edit to comunitis-package.json invalidates the signature. Refresh file
# hashes and re-sign before committing or tagging a release.

GO ?= go

.PHONY: help init files sign check check-dev test vet fmt version release clean

help:
	@echo "Brawn Comunitis package"
	@echo ""
	@echo "  make check-dev   validate unsigned (fresh checkout / CI)"
	@echo "  make test        go test ./... and go vet ./..."
	@echo "  make fmt         gofmt the Go sources"
	@echo "  make init        create .maintainer.key and sign the manifest"
	@echo "  make files       refresh signed schema hashes"
	@echo "  make sign        re-sign the manifest"
	@echo "  make check       require signature and file hashes"
	@echo "  make version V=0.2.0  update the manifest version"
	@echo "  make release     files -> sign -> check, then print tag steps"

init:
	$(GO) run ./cmd/pkgtool init

files:
	$(GO) run ./cmd/pkgtool files

sign:
	$(GO) run ./cmd/pkgtool sign

check:
	$(GO) run ./cmd/pkgtool check --require-signature --require-file-hashes

check-dev:
	$(GO) run ./cmd/pkgtool check --allow-unsigned --skip-artifacts

test:
	$(GO) test ./...
	$(GO) vet ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w ./cmd ./brawn

version:
	$(GO) run ./cmd/pkgtool version -set "$(V)"

release:
	$(GO) run ./cmd/pkgtool files
	$(GO) run ./cmd/pkgtool sign
	@v=$$($(GO) run ./cmd/pkgtool version -print); \
	$(GO) run ./cmd/pkgtool check --require-signature --require-file-hashes --expect-version "$$v" || exit $$?; \
	echo ""; \
	echo "Release $$v is ready. Commit and tag with a no-v tag:"; \
	echo "  git add comunitis-package.json comunitis-package.sig schema/"; \
	echo "  git commit -m \"release $$v\""; \
	echo "  git tag $$v"; \
	echo "  git push && git push --tags"

clean:
	rm -rf .build
