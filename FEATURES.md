# Brawn feature checklist

This is the local, honest scoreboard for Slack parity. **Package** is ticked
only when the `io.comunitis.brawn` contract (schema, body/link vocabulary, Go
helper and tests) supports the capability. **Web** records the reference client
in `brawn-frontend`: `Preview` means it works against the local-first reference
store, not against a live Comunitis server yet.

Slack changes its product continuously. This inventory is a snapshot of
publicly documented Slack capabilities across Free, Pro, Business+, Enterprise
and Enterprise Grid plans (Slack Help Center, plan comparisons and release
notes), reviewed **2026-12-22**. Billing, plan packaging and platform services
that only exist inside hosted Slack are listed for completeness and marked not
applicable where appropriate.

Legend: `[x]` supported by the local package · `[ ]` not yet supported ·
`Preview` web feature on the local reference store · `—` not in the web client.

## 1. Workspace and channels

| Done | Feature | Web | Notes |
|---|---|---|---|
| [x] | Thread-native workspace / org root | Preview | `brawn.org.1` is the single root thread |
| [x] | Channels as org children | Preview | `brawn.channel.1` under the channels directory |
| [x] | Public channel discovery and preview | Preview | Unjoined public channels can be read |
| [x] | Join and leave a public channel | Preview | Membership is a `brawn.channel.member` link |
| [x] | Create a channel | Preview | Creator becomes moderator |
| [x] | Channel name, topic and purpose | Preview | Editable by moderators |
| [x] | Channel membership directory | Preview | Link fields carry role and notify level |
| [x] | Channel moderation role | Preview | `moderator` vs `member` on the membership link |
| [x] | Channel archive flag | — | `archived` is in the channel body; no archive UI |
| [ ] | Per-user channel sections/categories | — | |
| [ ] | Channel bookmarks and tabs | — | |
| [ ] | Channel canvases | — | |
| [ ] | Channel posting permissions | — | Type-wide roles are not per-channel ACLs |
| [ ] | Default channels and auto-join | — | |
| [ ] | Channel recommendations | — | |
| [ ] | Convert public channel to private (and back) | — | Private channels are blocked on the privacy layer |
| [ ] | Transfer channel ownership | — | Multiple moderator links are representable, no UI flow |
| [ ] | Announcement channels / org-wide posting rules | — | |
| [ ] | Slack Connect channels | — | External organisation federation is not built |

## 2. Messaging and composer

| Done | Feature | Web | Notes |
|---|---|---|---|
| [x] | Top-level channel messages | Preview | `brawn.message.1` children of a channel |
| [x] | Markdown text: bold, italic, inline code, quote, links, lists, headings, fenced code | Preview | `brawn.markdown.1`; safe React renderer, no raw HTML |
| [x] | Emoji in message text | Preview | Composer emoji picker inserts Unicode emoji |
| [x] | Member mentions | Preview | `@handle` autocomplete inserts text and writes mention links |
| [x] | Edit own message | Preview | Replaces body; Comunitis entries keep history |
| [x] | Delete own message as tombstone | Preview | Node stays so nested replies survive |
| [x] | Like a message | Preview | One `brawn.like` link per member/message |
| [x] | Reply in a thread (including nested replies) | Preview | See section 3 |
| [x] | Broadcast reply flag (“also send to channel” data) | — | `broadcast` is in the message body; no web toggle yet |
| [x] | Message length and body validation | Preview | Shared body cases; 40,000-character message limit |
| [ ] | `@channel`, `@here`, `@everyone` special mentions | — | Plain text only; no special fan-out semantics |
| [ ] | Multiple emoji reactions and custom emoji | — | Current contract is a like; richer reactions need separate links/threads |
| [ ] | Emoji reaction skin tones | — | |
| [ ] | GIF picker and GIF search | — | |
| [ ] | File, image, video and audio attachments | — | Planned with file storage references |
| [ ] | Voice messages and audio clips | — | |
| [ ] | Rich link previews / unfurls | — | |
| [ ] | Message forwarding and sharing | — | |
| [ ] | Copy message link | — | Thread URLs are addressable, no copy-link action yet |
| [ ] | Edit history viewer | — | Data exists in Comunitis entries; no reader UI or helper |
| [ ] | Message formatting toolbar | Preview | UI-only; backend format is Markdown |
| [ ] | Drafts persisted across reloads/devices | — | Composer text is in-memory only |
| [ ] | Scheduled send / send later | — | |
| [ ] | Message reminders | — | |
| [ ] | Slash commands | — | |
| [ ] | Message shortcuts | — | |
| [ ] | Save for later | Preview placeholder | Later view is explicitly a placeholder; no save link yet |
| [ ] | Pin and unpin messages | — | |
| [ ] | Mark a message unread | — | |
| [ ] | Follow / unfollow a thread | — | Threads view derives participation, no follow link |
| [ ] | Offline compose with outbox sync | — | Core leaves a seam; not implemented |
| [ ] | Rich block/WYSIWYG messages (Block Kit style) | — | |
| [ ] | Slackbot reminders and shortcuts | — | |

## 3. Threads and conversations

| Done | Feature | Web | Notes |
|---|---|---|---|
| [x] | Threaded replies | Preview | Replies are child message threads |
| [x] | Recursive / nested replies | Preview | Reply to a reply; depth is bounded only by the tree |
| [x] | Thread pane | Preview | URL-addressable `?thread=<root>` |
| [x] | Reply targeting inside a thread | Preview | Replying to a nested reply creates a child thread |
| [x] | Thread participant summary | Preview | Derived avatars, reply count, last reply time |
| [x] | Thread mention/reply notifications | Preview | Rebuildable notification projection |
| [ ] | Threads follow/unfollow subscription | — | No explicit follow link |
| [ ] | Thread summary / AI digest | — | |
| [ ] | Multi-pane / split view | — | |

## 4. Notifications and attention

| Done | Feature | Web | Notes |
|---|---|---|---|
| [x] | Notification inbox as a thread | Preview | One `brawn.inbox.1` per member with notification children |
| [x] | Mention notifications | Preview | Projected from mention links while member of the channel |
| [x] | Reply notifications | Preview | Projected for the parent author |
| [x] | Read/unread notification state | Preview | `brawn.notification.read` link |
| [x] | Mark all notifications read | Preview | Reference store loops read links; no bulk write primitive |
| [x] | Activity feed | Preview | All/unread tabs and per-item read toggles |
| [x] | Channel-specific notification levels | Preview | All / mentions / muted on membership link |
| [x] | Read markers for channel unread counts | Preview | `brawn.read.marker` link; derived counts |
| [x] | Rebuildable notification projection with dedupe | Preview | Re-running produces the same keys |
| [ ] | Desktop/browser notifications | — | |
| [ ] | Mobile push notifications | — | |
| [ ] | Email notifications and digests | — | |
| [ ] | Notification schedule / Do Not Disturb | — | |
| [ ] | Pause notifications | — | |
| [ ] | Custom notification keywords / highlight words | — | |
| [ ] | Notification sounds | — | |
| [ ] | Thread-level notification preferences | — | |
| [ ] | Badge counts on OS app icons | — | |
| [ ] | Mention/reaction activity beyond mentions and replies | — | Like notifications are not generated |
| [ ] | Server-side reliable delivery queue / push worker | — | Projection is client side; no background service |

## 5. Search

| Done | Feature | Web | Notes |
|---|---|---|---|
| [ ] | Workspace-wide message search backed by an index | Preview (local demo) | Command palette searches the local snapshot only |
| [ ] | Channel search | Preview (local demo) | |
| [ ] | People search | Preview (local demo) | |
| [ ] | Search operators and filters (`from:`, `in:`, `before:`, `has:`) | — | |
| [ ] | File search | — | |
| [ ] | Saved searches | — | |
| [ ] | Recent searches | — | |
| [ ] | Result context and jump-to-message highlighting | Preview | Opening a result focuses the target message |
| [ ] | Search across joined + public channels with permission filtering | — | No live permission boundary yet |

## 6. Direct messages and external collaboration

| Done | Feature | Web | Notes |
|---|---|---|---|
| [ ] | One-to-one direct messages | — | Blocked on real privacy enforcement |
| [ ] | Group direct messages | — | |
| [ ] | Message yourself / personal notes | — | |
| [ ] | Hide, close and reopen DMs | — | |
| [ ] | DM requests | — | |
| [ ] | Slack Connect direct messages | — | |
| [ ] | External guests in DMs | — | |
| [ ] | Cross-workspace DMs | — | |
| [ ] | External invitations and cross-org channels | — | |
| [ ] | Per-conversation encryption / key distribution | — | Required before DMs are ticked |

## 7. Files, media, canvases, lists and clips

| Done | Feature | Web | Notes |
|---|---|---|---|
| [ ] | File upload (button, drag-drop, paste) | — | |
| [ ] | File browser and file search | — | |
| [ ] | File comments and sharing controls | — | |
| [ ] | Image previews and galleries | — | |
| [ ] | PDF and document previews | — | |
| [ ] | Slack Clips (video/audio/screen recordings) | — | |
| [ ] | Slack Canvases | — | |
| [ ] | Slack Lists | — | |
| [ ] | File retention and storage limits | — | |
| [ ] | External file links with expiry | — | |
| [ ] | Attachment threads linked to messages | — | Reserved for the file-storage batch |

## 8. People, profiles and membership

| Done | Feature | Web | Notes |
|---|---|---|---|
| [x] | Member profile thread | Preview | `brawn.member.1` under the members directory |
| [x] | Display name, handle, title, bio, pronouns | Preview | Validated body fields |
| [x] | Custom status text and emoji | Preview | Stored on the profile thread |
| [x] | Avatar color / identity accent | Preview | Initials avatar with eight accent presets |
| [x] | Edit own profile | Preview | Shared handle uniqueness is client-side |
| [x] | Member directory | Preview | People card and member lists |
| [x] | Account binding field | — | `accountId` in the body; live binding flow not built |
| [ ] | Real-time presence (active/away/DND) | — | Green presence dot is cosmetic, not live presence |
| [ ] | Profile photos and cropping | — | |
| [ ] | Time zone and working hours | — | |
| [ ] | Custom profile fields | — | |
| [ ] | User groups and `@group` mentions | — | |
| [ ] | Workspace owners/admins management | — | Package declares member/admin roles, no admin UI |
| [ ] | Invite by email, invite links, pending invites | Preview link only | Invite modal copies a preview link; it does not bind an account |
| [ ] | Account onboarding, device pairing and key recovery | — | Comunitis-native flow still required |
| [ ] | Guest and multi-channel guest accounts | — | |
| [ ] | Deactivate, reactivate and remove members | — | |
| [ ] | SCIM provisioning and deprovisioning | — | |
| [ ] | Org chart and profile maps | — | |

## 9. Huddles and calling

| Done | Feature | Web | Notes |
|---|---|---|---|
| [ ] | Audio huddles in channels | — | Candidate integration: `io.comunitis.stream` (LiveKit) |
| [ ] | Video huddles | — | |
| [ ] | Screen sharing | — | |
| [ ] | Huddle threads | — | |
| [ ] | Huddle reactions and raised hands | — | |
| [ ] | Live captions and transcripts | — | |
| [ ] | Huddle recording | — | |
| [ ] | Huddle links and join from a thread | — | |
| [ ] | Phone calling | — | |

## 10. Automation, apps and developer platform

| Done | Feature | Web | Notes |
|---|---|---|---|
| [ ] | App directory and app installation | — | |
| [ ] | Bot users | — | |
| [ ] | Slash commands and message shortcuts | — | |
| [ ] | Incoming and outgoing webhooks | — | |
| [ ] | Workflow Builder | — | |
| [ ] | Workflow templates | — | |
| [ ] | Scheduled workflows and triggers | — | |
| [ ] | App Home and modals | — | |
| [ ] | Block Kit rich interactive messages | — | |
| [ ] | Events API subscriptions | — | |
| [ ] | Web API and Admin API | — | |
| [ ] | OAuth scopes and app permissions | — | |
| [ ] | Audit log API | — | |
| [ ] | App approval / allowlists | — | |
| [ ] | Custom integrations with external services | — | |

## 11. Slack AI and agents

| Done | Feature | Web | Notes |
|---|---|---|---|
| [ ] | Channel recaps / catch-up summaries | — | |
| [ ] | Thread summaries | — | |
| [ ] | AI search answers | — | |
| [ ] | Compose assistance and tone editing | — | |
| [ ] | Translation | — | |
| [ ] | File and canvas summaries | — | |
| [ ] | AI apps and agents | — | |
| [ ] | Workspace AI admin controls and data controls | — | |

## 12. Administration, security and compliance

| Done | Feature | Web | Notes |
|---|---|---|---|
| [x] | Workspace name, slug and description | Preview | In the org body; no full admin console |
| [x] | Package roles for members and admins | — | Declared in schema; server enforcement must be verified live |
| [ ] | Workspace settings and branding console | — | |
| [ ] | Billing, plans and subscription management | — | Not applicable to a self-hosted package; no hosted plan logic |
| [ ] | Workspace analytics and usage reports | — | |
| [ ] | SSO (SAML/OIDC) | — | Comunitis deployment concern |
| [ ] | Two-factor authentication | — | Comunitis uses key-based identity, not Brawn passwords |
| [ ] | Password policies | — | N/A: Brawn has no passwords |
| [ ] | Session and device management | — | |
| [ ] | Domain claiming and join rules | — | |
| [ ] | Enterprise Key Management (EKM) | — | Candidate key-manager integration; not built |
| [ ] | Message and file retention policies | — | |
| [ ] | Workspace and compliance data export | — | |
| [ ] | eDiscovery and legal holds | — | |
| [ ] | Audit logs and access logs viewer | — | |
| [ ] | Data residency controls | — | |
| [ ] | HIPAA / FINRA / regulated compliance controls | — | |
| [ ] | Channel administration (bulk archive, ownership transfer) | — | |
| [ ] | Member and guest administration | — | |
| [ ] | App management and approval controls | — | |
| [ ] | Sharing and external-access policies | — | |

## 13. Accessibility, desktop and mobile

| Done | Feature | Web | Notes |
|---|---|---|---|
| [ ] | Screen-reader labels and semantic landmarks | Preview | Landmarks, live regions and labelled controls; no formal screen-reader audit yet |
| [ ] | Full keyboard navigation and visible focus | Preview | Focus-visible styling; modals trap focus and close on Escape |
| [ ] | Quick switcher (`⌘K` / `Ctrl+K`) | Preview | Channels, people and messages |
| [ ] | Respects reduced-motion preference | Preview | CSS motion reduction |
| [ ] | Light and dark themes | Preview | Semantic tokens; follows `prefers-color-scheme`, remembers choice |
| [ ] | Responsive narrow-screen layout | Preview | Drawer sidebar, bottom navigation, full-screen thread pane |
| [ ] | Dedicated high-contrast theme | — | Standard tokens target AA contrast; no separate HC mode |
| [ ] | Native desktop application | — | Headless core prepared; runtime not chosen |
| [ ] | Native mobile applications (iOS/Android) | — | Headless core prepared; runtime not chosen |
| [ ] | Offline mode and background sync | — | |
| [ ] | Localization / internationalization | — | |
| [ ] | Right-to-left layout support | — | |
| [ ] | Reduced data usage / media download controls | — | |

## What the first release actually ticks

- **Package:** thread-native org model, public channels, membership and
  moderation links, profiles, Markdown messages, nested replies, mentions,
  likes, read markers, tombstones, inboxes, notifications and notification read
  state, validation and upgrade errors.
- **Web preview:** home, activity, threads, channel timeline, nested reply pane,
  like and reply actions, mention autocomplete, Markdown composer, profile
  editing, public channel join/preview, channel details and notification
  settings, command palette, create-channel flow, light/dark themes and
  responsive layouts — all on the local-first reference store.
- **Not yet:** live Comunitis transport, onboarding/device recovery, private
  channels, DMs, files, workspace-wide search, background notification delivery
  and every advanced Slack/Enterprise capability above.

When a capability moves from [ ] to [x], add or point to a test/contract case
that proves it and (if applicable) update the web column.
