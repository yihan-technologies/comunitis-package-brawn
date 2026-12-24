# AGENTS.md

This repository is a **Comunitis package**. It declares schema and ships a
stdlib-only Go helper plus JSON Schema/test vectors. It has no expression,
microservice or container image. The server installs it through `PACKAGE_FETCH`
and appends its package-scoped root block through `PACKAGE_APPLY`.

## Read first

- `README.md` — data model, link vocabulary, permissions and limitations.
- `FEATURES.md` — Slack feature checklist and the source of truth for what the
  package does and does not claim.
- `schema/schema.dsl` — Brawn-owned link types and roles. It does not redeclare
  the Threads object type.
- `brawn/constants.go`, `brawn/codec.go` — the executable contract.
- `schema/json/brawn.schema.json`, `testdata/contract.json`,
  `testdata/body_cases.json` — the shared contract and cases. Keep them aligned
  with `brawn/` and with `brawn-frontend/packages/core`.

## Rules that are easy to get wrong

- **Threads owns the objects.** Brawn domain data is Threads object `3000`.
  Do not add a parallel Brawn object type.
- **Brawn owns typed links.** Link IDs `5000–5099` belong to Brawn. Do not use
  Threads `connected` link `3001` for Brawn relationships: it allows only one
  relationship per ordered thread pair, which breaks authorship + mention or
  mention + like between the same threads.
- **Schema is append-only in practice.** Adding a body field is backward
  compatible; changing meaning or removing a field requires a new content type
  version such as `brawn.message.2`. Readers ignore unknown fields and reject
  unsupported major content types.
- **No timestamps in bodies.** Object and entry timestamps come from Comunitis.
  Edited/deleted state is in the message body; history comes from object
  entries.
- **Deletion is a tombstone.** A deleted message keeps its thread node so nested
  replies survive. Do not hard-delete nodes with children.
- **Parent rules are client-side.** The server enforces unique link pairs, not
  a single parent or the Brawn hierarchy. `brawn.ValidateParent` is the check.
- **Private content is not implemented.** All release-one channels are visible
  to workspace members. Do not claim private channels or DMs in docs or UI.
- **Sign last.** Finish with `make files`, `make sign`, `make check`. Never
  commit `.maintainer.key`. Releases use tags without a leading `v`.

## Commands

```bash
make test        # go test ./... + go vet ./...
make check-dev   # unsigned validation
make init        # create maintainer key and sign (release)
make files       # refresh schema file hashes
make sign        # re-sign manifest
make check       # signature + hashes
make version V=0.2.0
```

After editing `testdata/*.json`, run the sync in the sibling frontend:
`cd ../brawn-frontend && npm run sync-contract`.
