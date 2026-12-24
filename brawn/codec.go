package brawn

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Limits are shared with the JSON Schema and the TypeScript core.
const (
	MaxBodyBytes       = 65000
	MaxOrgName         = 80
	MaxChannelName     = 64
	MaxChannelTopic    = 250
	MaxChannelPurpose  = 500
	MaxMemberHandle    = 32
	MaxMemberName      = 80
	MaxMemberTitle     = 120
	MaxMemberBio       = 500
	MaxStatusText      = 100
	MaxMessageText     = 40000
	MaxAccountIDLength = 64
)

var (
	slugPattern        = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,47}$`)
	channelNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,63}$`)
	handlePattern      = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*(?:\.[a-z0-9_-]+)*$`)
	accountIDPattern   = regexp.MustCompile(`^[0-9]{1,64}$`)
	accentPattern      = regexp.MustCompile(`^[a-z][a-z0-9-]{1,23}$`)
	mentionPattern     = regexp.MustCompile(`(?:^|[^a-zA-Z0-9_])@([a-z0-9][a-z0-9_-]*(?:\.[a-z0-9_-]+)*)`)
)

// ValidationError reports one invalid body field.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return "brawn: " + e.Message
	}
	return fmt.Sprintf("brawn: %s: %s", e.Field, e.Message)
}

// UnsupportedContentTypeError reports a content type this helper cannot decode.
type UnsupportedContentTypeError struct {
	ContentType string
}

func (e *UnsupportedContentTypeError) Error() string {
	return fmt.Sprintf("brawn: unsupported content type %q (this helper understands schema version 1 content types)", e.ContentType)
}

// Body is one decoded Brawn thread body.
type Body interface {
	ContentType() string
	Validate() error
}

// Org is the body of the single root Brawn org thread.
type Org struct {
	SchemaVersion int    `json:"schemaVersion"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	Description   string `json:"description,omitempty"`
}

func (*Org) ContentType() string { return TypeOrg }

// Validate checks the org body.
func (o *Org) Validate() error {
	if o.SchemaVersion != SchemaVersion {
		return &ValidationError{Field: "schemaVersion", Message: fmt.Sprintf("must be %d", SchemaVersion)}
	}
	if err := requiredText("name", o.Name, MaxOrgName); err != nil {
		return err
	}
	if err := requiredPattern("slug", o.Slug, slugPattern, "lowercase letters, digits and hyphens"); err != nil {
		return err
	}
	if err := optionalText("description", o.Description, 500); err != nil {
		return err
	}
	return nil
}

// Directory is a body of an org-level directory thread (channels, members or
// notifications).
type Directory struct {
	SchemaVersion int    `json:"schemaVersion"`
	Kind          string `json:"kind"`
}

func (*Directory) ContentType() string { return TypeDirectory }

// Validate checks the directory body.
func (d *Directory) Validate() error {
	if d.SchemaVersion != SchemaVersion {
		return &ValidationError{Field: "schemaVersion", Message: fmt.Sprintf("must be %d", SchemaVersion)}
	}
	switch d.Kind {
	case DirectoryChannels, DirectoryMembers, DirectoryNotifications:
		return nil
	default:
		return &ValidationError{Field: "kind", Message: "must be channels, members or notifications"}
	}
}

// Channel is the body of a channel thread. Membership and authorship are links,
// not body fields.
type Channel struct {
	SchemaVersion int    `json:"schemaVersion"`
	Name          string `json:"name"`
	Topic         string `json:"topic,omitempty"`
	Purpose       string `json:"purpose,omitempty"`
	Archived      bool   `json:"archived,omitempty"`
}

func (*Channel) ContentType() string { return TypeChannel }

// Validate checks the channel body.
func (c *Channel) Validate() error {
	if c.SchemaVersion != SchemaVersion {
		return &ValidationError{Field: "schemaVersion", Message: fmt.Sprintf("must be %d", SchemaVersion)}
	}
	if err := requiredPattern("name", c.Name, channelNamePattern, "lowercase letters, digits, - and _"); err != nil {
		return err
	}
	if err := optionalText("topic", c.Topic, MaxChannelTopic); err != nil {
		return err
	}
	if err := optionalText("purpose", c.Purpose, MaxChannelPurpose); err != nil {
		return err
	}
	return nil
}

// MemberStatus is a short custom status.
type MemberStatus struct {
	Text  string `json:"text"`
	Emoji string `json:"emoji,omitempty"`
}

// Member is the body of a member profile thread. AccountID binds the profile to
// a Comunitis account/key; credentials are never stored in thread bodies.
type Member struct {
	SchemaVersion int           `json:"schemaVersion"`
	Handle        string        `json:"handle"`
	DisplayName   string        `json:"displayName"`
	AccountID     string        `json:"accountId"`
	Title         string        `json:"title,omitempty"`
	Bio           string        `json:"bio,omitempty"`
	Pronouns      string        `json:"pronouns,omitempty"`
	Accent        string        `json:"accent,omitempty"`
	Status        *MemberStatus `json:"status,omitempty"`
}

func (*Member) ContentType() string { return TypeMember }

// Validate checks the member body.
func (m *Member) Validate() error {
	if m.SchemaVersion != SchemaVersion {
		return &ValidationError{Field: "schemaVersion", Message: fmt.Sprintf("must be %d", SchemaVersion)}
	}
	if err := requiredPattern("handle", m.Handle, handlePattern, "lowercase letters, digits, ., _ and -"); err != nil {
		return err
	}
	if err := requiredText("displayName", m.DisplayName, MaxMemberName); err != nil {
		return err
	}
	if err := requiredPattern("accountId", m.AccountID, accountIDPattern, "a decimal Comunitis account ID"); err != nil {
		return err
	}
	if err := optionalText("title", m.Title, MaxMemberTitle); err != nil {
		return err
	}
	if err := optionalText("bio", m.Bio, MaxMemberBio); err != nil {
		return err
	}
	if err := optionalText("pronouns", m.Pronouns, 40); err != nil {
		return err
	}
	if m.Accent != "" {
		if err := requiredPattern("accent", m.Accent, accentPattern, "a lowercase palette name"); err != nil {
			return err
		}
	}
	if m.Status != nil {
		if err := requiredText("status.text", m.Status.Text, MaxStatusText); err != nil {
			return err
		}
		if err := optionalText("status.emoji", m.Status.Emoji, 16); err != nil {
			return err
		}
	}
	return nil
}

// Message is the body of a channel message or a nested reply. The parent child
// link says which channel or message the node belongs to; author, mentions and
// likes are links.
type Message struct {
	SchemaVersion int    `json:"schemaVersion"`
	Format        string `json:"format"`
	Text          string `json:"text"`
	State         string `json:"state"`
	// Broadcast marks a reply that should also be shown in the channel timeline.
	Broadcast bool `json:"broadcast,omitempty"`
}

func (*Message) ContentType() string { return TypeMessage }

// Validate checks the message body.
func (m *Message) Validate() error {
	if m.SchemaVersion != SchemaVersion {
		return &ValidationError{Field: "schemaVersion", Message: fmt.Sprintf("must be %d", SchemaVersion)}
	}
	if m.Format != MessageFormatMarkdown {
		return &ValidationError{Field: "format", Message: fmt.Sprintf("must be %q", MessageFormatMarkdown)}
	}
	switch m.State {
	case MessageActive:
		if strings.TrimSpace(m.Text) == "" {
			return &ValidationError{Field: "text", Message: "must not be empty for an active message"}
		}
	case MessageDeleted:
		if m.Text != "" {
			return &ValidationError{Field: "text", Message: "must be empty for a deleted message"}
		}
		if m.Broadcast {
			return &ValidationError{Field: "broadcast", Message: "must be false for a deleted message"}
		}
	default:
		return &ValidationError{Field: "state", Message: "must be active or deleted"}
	}
	if err := optionalText("text", m.Text, MaxMessageText); err != nil {
		return err
	}
	return nil
}

// Deleted returns the tombstone form of a message. The thread node stays in the
// tree so nested replies survive; history is read from Comunitis object history.
func (m Message) Deleted() Message {
	m.State = MessageDeleted
	m.Text = ""
	m.Broadcast = false
	return m
}

// Inbox is the body of one member's notification inbox thread. Ownership is the
// LinkTypeInboxOwner link, not a body field.
type Inbox struct {
	SchemaVersion int `json:"schemaVersion"`
}

func (*Inbox) ContentType() string { return TypeInbox }

// Validate checks the inbox body.
func (i *Inbox) Validate() error {
	if i.SchemaVersion != SchemaVersion {
		return &ValidationError{Field: "schemaVersion", Message: fmt.Sprintf("must be %d", SchemaVersion)}
	}
	return nil
}

// Notification is the body of one notification thread. The subject is also
// carried by the LinkTypeNotificationSubject link; SubjectID is a denormalized
// fallback for clients whose link view is incomplete. Hidden marks a projection
// entry that no longer corresponds to current source content (for example a
// mention removed by an edit) without deleting the thread.
type Notification struct {
	SchemaVersion int    `json:"schemaVersion"`
	Kind          string `json:"kind"`
	SubjectID     string `json:"subjectId,omitempty"`
	Hidden        bool   `json:"hidden,omitempty"`
}

func (*Notification) ContentType() string { return TypeNotification }

// Validate checks the notification body.
func (n *Notification) Validate() error {
	if n.SchemaVersion != SchemaVersion {
		return &ValidationError{Field: "schemaVersion", Message: fmt.Sprintf("must be %d", SchemaVersion)}
	}
	switch n.Kind {
	case NotificationMention, NotificationReply, NotificationChannel:
	default:
		return &ValidationError{Field: "kind", Message: "must be mention, reply or channel"}
	}
	if n.SubjectID != "" && !accountIDPattern.MatchString(n.SubjectID) {
		return &ValidationError{Field: "subjectId", Message: "must be a decimal Comunitis thread ID"}
	}
	return nil
}

func requiredText(field, value string, max int) error {
	if strings.TrimSpace(value) == "" {
		return &ValidationError{Field: field, Message: "must not be empty"}
	}
	if !utf8.ValidString(value) {
		return &ValidationError{Field: field, Message: "must be valid UTF-8"}
	}
	if n := utf8.RuneCountInString(value); n > max {
		return &ValidationError{Field: field, Message: fmt.Sprintf("must be at most %d characters", max)}
	}
	if hasControl(value) {
		return &ValidationError{Field: field, Message: "must not contain control characters"}
	}
	return nil
}

func optionalText(field, value string, max int) error {
	if value == "" {
		return nil
	}
	if !utf8.ValidString(value) {
		return &ValidationError{Field: field, Message: "must be valid UTF-8"}
	}
	if n := utf8.RuneCountInString(value); n > max {
		return &ValidationError{Field: field, Message: fmt.Sprintf("must be at most %d characters", max)}
	}
	if hasControl(value) {
		return &ValidationError{Field: field, Message: "must not contain control characters"}
	}
	return nil
}

func requiredPattern(field, value string, pattern *regexp.Regexp, description string) error {
	if value == "" {
		return &ValidationError{Field: field, Message: "must not be empty"}
	}
	if !pattern.MatchString(value) {
		return &ValidationError{Field: field, Message: "must be " + description}
	}
	return nil
}

// hasControl rejects C0 controls and DEL except tab/newline/carriage return,
// which are valid inside Markdown and multi-line fields.
func hasControl(s string) bool {
	for _, r := range s {
		if r == '\n' || r == '\r' || r == '\t' {
			continue
		}
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

// Encode validates and encodes a body as compact JSON. Struct field order makes
// the output deterministic for the same value.
func Encode(body Body) ([]byte, error) {
	if body == nil {
		return nil, errors.New("brawn: nil body")
	}
	if err := body.Validate(); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("brawn: encode body: %w", err)
	}
	if len(raw) > MaxBodyBytes {
		return nil, &ValidationError{Field: "body", Message: fmt.Sprintf("encoded body is %d bytes, maximum is %d", len(raw), MaxBodyBytes)}
	}
	return raw, nil
}

// Decode decodes a body for a known Brawn content type. Unknown JSON fields are
// ignored so newer minor data remains readable. Unsupported content types,
// including future major versions, return UnsupportedContentTypeError.
func Decode(contentType string, raw []byte) (Body, error) {
	if len(raw) > MaxBodyBytes {
		return nil, &ValidationError{Field: "body", Message: fmt.Sprintf("encoded body is %d bytes, maximum is %d", len(raw), MaxBodyBytes)}
	}
	var body Body
	switch contentType {
	case TypeOrg:
		body = &Org{}
	case TypeDirectory:
		body = &Directory{}
	case TypeChannel:
		body = &Channel{}
	case TypeMember:
		body = &Member{}
	case TypeMessage:
		body = &Message{}
	case TypeInbox:
		body = &Inbox{}
	case TypeNotification:
		body = &Notification{}
	default:
		return nil, &UnsupportedContentTypeError{ContentType: contentType}
	}
	if err := json.Unmarshal(raw, body); err != nil {
		return nil, fmt.Errorf("brawn: decode %s body: %w", contentType, err)
	}
	if err := body.Validate(); err != nil {
		return nil, err
	}
	return body, nil
}

// ExtractMentions returns unique mentioned handles in first-seen order. It is
// intentionally conservative: handles are resolved by the caller against the
// member directory before mention links or notifications are written.
func ExtractMentions(text string) []string {
	matches := mentionPattern.FindAllStringSubmatch(text, -1)
	seen := make(map[string]struct{}, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		handle := m[1]
		if _, ok := seen[handle]; ok {
			continue
		}
		seen[handle] = struct{}{}
		out = append(out, handle)
	}
	return out
}
