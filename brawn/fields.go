package brawn

import (
	"encoding/binary"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Field is one encoded object or link field. Comunitis uses the same field
// block format for both.
type Field struct {
	ID         uint8
	UpdateType uint8
	Value      []byte
}

const maxFieldValueLength = 65535 - 5

var isoTimePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?(?:Z|[+-]\d{2}:\d{2})$`)

// EncodeFields builds the Comunitis field block:
//
//	FieldLen(2 LE) | FieldID(1) | UpdateType(1) | EncryptionLevel(1) | Value(N)
func EncodeFields(fields ...Field) ([]byte, error) {
	total := 0
	for _, f := range fields {
		if len(f.Value) > maxFieldValueLength {
			return nil, fmt.Errorf("brawn: field %d value is %d bytes, maximum is %d", f.ID, len(f.Value), maxFieldValueLength)
		}
		switch f.UpdateType {
		case UpdateDelete, UpdateSet, UpdateAppend:
		default:
			return nil, fmt.Errorf("brawn: field %d has unknown update type %d", f.ID, f.UpdateType)
		}
		total += 5 + len(f.Value)
	}
	out := make([]byte, total)
	off := 0
	for _, f := range fields {
		n := 5 + len(f.Value)
		binary.LittleEndian.PutUint16(out[off:], uint16(n))
		out[off+2] = f.ID
		out[off+3] = f.UpdateType
		out[off+4] = 0
		copy(out[off+5:], f.Value)
		off += n
	}
	return out, nil
}

// NewThreadFields builds the field block for a new Brawn thread object. It sets
// the Threads package's body (field 1) and type (field 2) fields.
func NewThreadFields(body Body) ([]byte, error) {
	raw, err := Encode(body)
	if err != nil {
		return nil, err
	}
	return EncodeFields(
		Field{ID: ThreadFieldBody, UpdateType: UpdateSet, Value: raw},
		Field{ID: ThreadFieldType, UpdateType: UpdateSet, Value: []byte(body.ContentType())},
	)
}

// UpdateThreadFields builds a field block that replaces an existing thread's
// body. Content type and node identity do not change.
func UpdateThreadFields(body Body) ([]byte, error) {
	raw, err := Encode(body)
	if err != nil {
		return nil, err
	}
	return EncodeFields(Field{ID: ThreadFieldBody, UpdateType: UpdateSet, Value: raw})
}

// ValidateChannelMemberFields checks channel membership link metadata.
func ValidateChannelMemberFields(role, notify string) error {
	switch role {
	case ChannelRoleMember, ChannelRoleModerator:
	default:
		return fmt.Errorf("brawn: channel member role must be %q or %q", ChannelRoleMember, ChannelRoleModerator)
	}
	switch notify {
	case NotifyAll, NotifyMentions, NotifyMuted:
		return nil
	default:
		return fmt.Errorf("brawn: channel notification setting must be %s, %s or %s", NotifyAll, NotifyMentions, NotifyMuted)
	}
}

// ChannelMemberLinkFields builds the fields for a brawn.channel.member link
// without a joinedAt timestamp (legacy-compatible form).
func ChannelMemberLinkFields(role, notify string) ([]byte, error) {
	return ChannelMemberLinkFieldsAt(role, notify, "")
}

// ChannelMemberLinkFieldsAt builds the fields for a brawn.channel.member link.
// joinedAt is optional; when supplied it must be RFC 3339 and records when the
// member joined so notification projection does not replay older mentions.
func ChannelMemberLinkFieldsAt(role, notify, joinedAt string) ([]byte, error) {
	if err := ValidateChannelMemberFields(role, notify); err != nil {
		return nil, err
	}
	fields := []Field{
		{ID: LinkFieldChannelMemberRole, UpdateType: UpdateSet, Value: []byte(role)},
		{ID: LinkFieldChannelMemberNotify, UpdateType: UpdateSet, Value: []byte(notify)},
	}
	if joinedAt != "" {
		if err := ValidateReadMarker(joinedAt, ""); err != nil {
			return nil, fmt.Errorf("brawn: channel member joinedAt: %w", err)
		}
		fields = append(fields, Field{ID: LinkFieldChannelMemberJoinedAt, UpdateType: UpdateSet, Value: []byte(joinedAt)})
	}
	return EncodeFields(fields...)
}

// ValidateReadMarker checks the read-marker metadata. lastReadAt must be an
// RFC 3339 timestamp and lastReadThread is the last thread observed at or
// before that time (empty is allowed for clients that only keep a timestamp).
func ValidateReadMarker(lastReadAt, lastReadThread string) error {
	if lastReadAt == "" {
		return errors.New("brawn: read marker lastReadAt must not be empty")
	}
	if !isoTimePattern.MatchString(lastReadAt) {
		return errors.New("brawn: read marker lastReadAt must be an RFC 3339 timestamp")
	}
	if _, err := time.Parse(time.RFC3339Nano, lastReadAt); err != nil {
		return fmt.Errorf("brawn: read marker lastReadAt: %w", err)
	}
	if strings.TrimSpace(lastReadThread) != lastReadThread {
		return errors.New("brawn: read marker lastReadThread must not have surrounding whitespace")
	}
	return nil
}

// ReadMarkerLinkFields builds the fields for a brawn.read.marker link.
func ReadMarkerLinkFields(lastReadAt, lastReadThread string) ([]byte, error) {
	if err := ValidateReadMarker(lastReadAt, lastReadThread); err != nil {
		return nil, err
	}
	fields := []Field{
		{ID: LinkFieldReadMarkerAt, UpdateType: UpdateSet, Value: []byte(lastReadAt)},
	}
	if lastReadThread != "" {
		fields = append(fields, Field{ID: LinkFieldReadMarkerThread, UpdateType: UpdateSet, Value: []byte(lastReadThread)})
	}
	return EncodeFields(fields...)
}
