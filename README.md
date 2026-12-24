# Brawn — a thread-native team workspace package for Comunitis

`io.comunitis.brawn` turns the Comunitis **Threads** package into a Slack-like
team workspace where every domain object is a thread and every relationship is
a link.

Brawn does not declare its own object type and does not keep a parallel
database. An organisation, channel, message, nested reply, member profile,
notification inbox and notification are all `io.comunitis.threads` thread
objects (`3000`) whose body and type identify their Brawn content. Brawn adds
**typed links** for relationships, plus roles, JSON Schemas, shared test
vectors and a stdlib-only Go helper.

The companion web client lives in
[`brawn-frontend`](https://github.com/yihan-technologies/brawn-frontend).

## Status

- **Runtime-ready package contract:** schema, JSON Schema, Go helper and tests.
- **Reference client:** the React/Vite web app in `brawn-frontend` exercises the
  full contract through an in-memory/local-first `DemoBrawnStore` and through
  the live `@brawn/live` transport. The live transport installs the pinned
  Threads + Brawn packages, bootstraps a workspace, reads/writes the Comuniti
  graph, materializes notifications and follows subscriptions.
- **Preview boundary:** release one is for public channels visible to workspace
  members. Private channels, DMs, self-serve invite redemption and account
  recovery are not yet completed and are not ticked in
  [`FEATURES.md`](./FEATURES.md).

## Data model

Package ID: `io.comunitis.brawn`. Dependency: `io.comunitis.threads ^1.0.0`.

```text
Org root (brawn.org.1)
├── Channels directory (brawn.directory.1, kind=channels)
│   └── #design-critique (brawn.channel.1)
│       └── Message (brawn.message.1)
│           └── Reply (brawn.message.1)
│               └── Nested reply (brawn.message.1)
├── Members directory (brawn.directory.1, kind=members)
│   └── Ada (brawn.member.1)
└── Notifications directory (brawn.directory.1, kind=notifications)
    └── Ada's inbox (brawn.inbox.1)
        └── Notification (brawn.notification.1)
```

Containment is always the Threads `child` link (`3000`). One org root exists per
Comuniti; a second workspace is a second Comuniti. Only the application can
create the root — a package install appends schema, not objects. Bootstrap
creates the org, its three directories, inboxes (one per member) and initial
channels, then keeps the root thread ID.

### Content types

Content type strings live in the Threads `type` field (`2`); bodies live as
UTF-8 JSON in the Threads `body` field (`1`).

| Type | Body | Purpose |
|---|---|---|
| `brawn.org.1` | `{ schemaVersion, name, slug, description? }` | Workspace root |
| `brawn.directory.1` | `{ schemaVersion, kind }` | `channels`, `members` or `notifications` container |
| `brawn.channel.1` | `{ schemaVersion, name, topic?, purpose?, archived? }` | Public channel |
| `brawn.member.1` | `{ schemaVersion, handle, displayName, accountId, title?, bio?, pronouns?, accent?, status? }` | Member profile |
| `brawn.message.1` | `{ schemaVersion, format, text, state, broadcast? }` | Top-level message or nested reply |
| `brawn.inbox.1` | `{ schemaVersion }` | One member's notification inbox thread |
| `brawn.notification.1` | `{ schemaVersion, kind, subjectId?, hidden? }` | One mention/reply/channel notification; `subjectId` is a denormalized fallback for `brawn.notification.subject` and `hidden` marks a stale projection entry |

Message format is `brawn.markdown.1`: UTF-8 Markdown owned by the client.
Deleted messages are tombstones (`state: "deleted"`, `text: ""`) so replies keep
their parent. Bodies never contain timestamps; Comunitis object entries are the
source of truth for added/updated times and edit history.

The canonical JSON Schema is
[`schema/json/brawn.schema.json`](./schema/json/brawn.schema.json). The shared
valid/invalid body cases are in
[`testdata/body_cases.json`](./testdata/body_cases.json) and are run by both
Go and TypeScript tests.

### Why Brawn has its own typed links

The Threads package's generic `connected` link (`3001`) is unique per ordered
pair of threads and carries one relationship type. That is not enough for
Brawn: Ada must be able to **author** a message and be **mentioned** by it, or
**like** a message that **mentions** her. Those are different relationships
between the same two threads.

Brawn therefore declares typed links in schema IDs `5000–5099`:

| ID | Name | Direction | Link fields |
|---:|---|---|---|
| 5000 | `brawn.channel.member` | member → channel | `role`: `member`/`moderator`; `notify`: `all`/`mentions`/`muted`; optional `joinedAt` (RFC 3339) |
| 5001 | `brawn.content.author` | channel/message → member | — |
| 5002 | `brawn.like` | member → message | — |
| 5003 | `brawn.mention` | message → member | — |
| 5004 | `brawn.notification.subject` | notification → subject thread | — |
| 5005 | `brawn.notification.read` | member → notification | — |
| 5006 | `brawn.read.marker` | member → channel | `lastReadAt` (RFC 3339), `lastReadThread` |
| 5007 | `brawn.inbox.owner` | member → inbox | — |

Each typed link is unique per ordered pair, so a member can like a given
message once. Authorship, mentions and likes can coexist. External packages can
still attach their own data to Brawn threads through their own links or the
Threads `connected` link — for example a Stream huddle attached to a channel or
message.

Link fields are descriptive metadata. They are not indexed and must not be used
as an authorisation boundary. Access decisions belong to Comunitis roles and,
for private content later, a dedicated key/ACL layer.

### Parent rules

`brawn.ValidateParent(parentType, parentBody, childType)` enforces:

- org is the single root and has no parent; directories live under org;
- channels, members and inboxes live directly under their matching directory;
- messages live under a channel or another message (nested replies);
- notifications live under a notification inbox.

The Comunitis server does not enforce single-parent trees or these content
rules. Writers call the helper (or the TypeScript equivalent) before creating a
child link. Concurrent or offline writers can still create an invalid tree;
clients should surface and reconcile it rather than claiming server-enforced
uniqueness.

## Notifications are a projection

Notification threads are a **rebuildable projection** of source content, not a
sender-side outbox:

- mention notifications come from `brawn.mention` links created while the
  recipient is a channel member;
- reply notifications come from messages whose parent is a message, for the
  parent's author, when the reply is added while that author is a member;
- the notification inbox is the recipient's `brawn.inbox.1` thread; each
  notification is a child;
- kind and subject are links (`brawn.notification.subject`), read state is a
  `brawn.notification.read` link, and summary text is derived from the subject
  rather than copied.

- **Every notification** may carry `subjectId` (decimal thread ID) as a
  denormalized fallback for `brawn.notification.subject` and `hidden: true` when
  a projection entry no longer matches source content. Clients skip hidden
  entries; they never have to delete links on notification objects.

Re-running the projection against the same domain state produces the same
`(recipient, subject, kind)` keys and reuses the same notification threads.
Deleting an inbox and re-running it reconstructs the notifications from source
messages. A notification materialized later takes the timestamp of the
mention/reply event, not the time the inbox was rebuilt. See
`brawn-frontend/packages/core/src/notifications.ts` for the reference
implementation and tests.

## Permissions

Brawn's schema declares roles against Threads object `3000`:

| Role | Grants |
|---|---|
| `pkg:io.comunitis.brawn:member` | create; link; view; personal all on own thread objects (update/delete/link/disable own) |
| `pkg:io.comunitis.brawn:admin` | all permissions on thread objects |

Assign after install with a signed root-config update:

```text
permission.link.enable: pkg:io.comunitis.brawn:member | <accountID> | 0 | 0
permission.link.enable: pkg:io.comunitis.brawn:admin  | <accountID> | 0 | 0
```

These roles are type-wide. They cannot express per-channel moderation or
private-channel access by themselves, and Brawn does not claim they do.
The live flow in `@brawn/live` is tested with the founder key (which holds
`super`). Before onboarding non-founder members, verify on the target Comunitis
that their granted Brawn member role permits the writes they need; UI-only
gating is not security.

## Installing

Packages are resolved by ID, repo and semver tag. The release tag must not
start with `v`.

```ts
const { block } = await client.fetchPackage(
  'io.comunitis.brawn',
  'https://github.com/yihan-technologies/comunitis-package-brawn',
  '0.1.3',
  {
    comunitiID,
    trustedPackageKeys: {
      'io.comunitis.brawn': '<pinned maintainer public key>',
      'io.comunitis.threads': '<pinned maintainer public key>',
    },
  },
)
await client.packageApply(block, { comunitiID })
```

The resolver installs `io.comunitis.threads ^1.0.0` from its manifest
dependency. Because a package cannot create objects, the client must bootstrap
the org root afterwards.

## Go helper

Module: `github.com/yihan-technologies/comunitis-package-brawn`.

```go
import "github.com/yihan-technologies/comunitis-package-brawn/brawn"
```

The helper is stdlib-only and transport-free. It encodes bodies and field
blocks; use the Go Comunitis SDK for `CreateObject`, `UpdateObject` and
`CreateLink`.

```go
// Create a channel thread body and its Threads field block.
body := &brawn.Channel{
    SchemaVersion: brawn.SchemaVersion,
    Name:          "design-critique",
    Topic:         "Work in progress, honest feedback",
}
fields, err := brawn.NewThreadFields(body) // body + type fields for the SDK
if err != nil { ... }

// Decode and validate a body read from a thread.
decoded, err := brawn.Decode(brawn.TypeChannel, rawBody)
if err != nil { ... }
channel := decoded.(*brawn.Channel)

// Build link fields for a channel membership link (ID 5000).
memberFields, err := brawn.ChannelMemberLinkFields(
    brawn.ChannelRoleMember, brawn.NotifyMentions,
)

// Validate a child before writing the Threads child link.
err = brawn.ValidateParent(brawn.TypeDirectory, channelsDirectoryBody, brawn.TypeChannel)

// Message tombstones preserve the node and its nested replies.
tombstone := msg.Deleted()
_, _ = brawn.UpdateThreadFields(&tombstone)
```

Key helpers:

- `Encode`, `Decode`, `NewThreadFields`, `UpdateThreadFields` — body codecs and
  Threads field blocks.
- `EncodeFields`, `ChannelMemberLinkFields`, `ReadMarkerLinkFields` — typed
  link field blocks.
- `ValidateParent`, `ValidateChannelMemberFields`, `ValidateReadMarker` —
  pre-write checks.
- `ExtractMentions(text)` — conservative handle extraction; resolve handles to
  members before writing mention links.
- `Message.Deleted()` — tombstone conversion.

## Contract upgrade policy

- Content types are versioned by the trailing numeric segment
  (`brawn.message.1`). A reader rejects an unsupported type with
  `UnsupportedContentTypeError`; it never guesses.
- Adding optional body fields is backward compatible within a major version.
  Readers ignore unknown fields; writers should start from a decoded known body
  so unknown fields are not silently copied forward by typed writers.
- Changing the meaning of a field or link, or removing one, requires a new
  content type major and a migration path.
- Link IDs are never reused. Retired IDs stay documented.
- Unknown `schemaVersion` values fail validation.

## Verification

```bash
make test        # go test ./... and go vet ./...
make check-dev   # pkgtool validation without a signature
make init        # generate the maintainer key and sign (release only)
make files && make sign && make check
```

Tests read the shared fixtures in `testdata/`. The frontend keeps copies in
`brawn-frontend/packages/core/fixtures`; run `npm run sync-contract` there after
changing a fixture.

## Limitations and next steps

- **Live transport limits:** `@brawn/live` reads links per target thread and
  reads messages from notification bodies + message text where the current
  graph-query link caches cannot be trusted after mutations. It works and is
  covered by a live integration suite, but larger workspaces will want batched
  link reads or an indexer.
- **Identity and invites:** Comunitis-native accounts and device keys still need
  an onboarding/recovery flow (key manager candidate). The demo invite link is a
  preview and does not bind an account.
- **Privacy:** private channels and DMs need server-enforced access or
  per-conversation encryption before they can be ticked.
- **Scale:** search and large workspaces need indexing/optional microservices;
  Threads body fields are not full-text indexed.
- **Feature parity:** see [`FEATURES.md`](./FEATURES.md) for the complete,
  honest checklist.
