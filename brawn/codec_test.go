package brawn

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
)

type bodyCase struct {
	Name        string          `json:"name"`
	ContentType string          `json:"contentType"`
	Body        json.RawMessage `json:"body"`
	Valid       bool            `json:"valid"`
}

func TestBodyCases(t *testing.T) {
	raw, err := os.ReadFile("../testdata/body_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []bodyCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("no body cases")
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			body, err := Decode(tc.ContentType, tc.Body)
			if tc.Valid {
				if err != nil {
					t.Fatalf("Decode: %v", err)
				}
				if body.ContentType() != tc.ContentType {
					t.Fatalf("ContentType = %q, want %q", body.ContentType(), tc.ContentType)
				}
				encoded, err := Encode(body)
				if err != nil {
					t.Fatalf("Encode: %v", err)
				}
				if _, err := Decode(tc.ContentType, encoded); err != nil {
					t.Fatalf("round-trip Decode: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Decode succeeded, want validation error")
			}
			var unsupported *UnsupportedContentTypeError
			if errors.As(err, &unsupported) {
				t.Fatalf("Decode returned unsupported type for a known fixture: %v", err)
			}
		})
	}
}

func TestDecodeUnsupportedContentType(t *testing.T) {
	_, err := Decode("brawn.message.2", []byte(`{"schemaVersion":1}`))
	var unsupported *UnsupportedContentTypeError
	if !errors.As(err, &unsupported) {
		t.Fatalf("err = %v, want UnsupportedContentTypeError", err)
	}
	if unsupported.ContentType != "brawn.message.2" {
		t.Fatalf("ContentType = %q", unsupported.ContentType)
	}
}

func TestExtractMentions(t *testing.T) {
	cases := []struct {
		text string
		want []string
	}{
		{"Hi @ada, meet @grace. @ada again", []string{"ada", "grace"}},
		{"email test@example.com is not a mention", nil},
		{"@ada.hop and @grace_hopper", []string{"ada.hop", "grace_hopper"}},
		{"no mentions here", nil},
	}
	for _, tc := range cases {
		if got := ExtractMentions(tc.text); !slices.Equal(got, tc.want) {
			t.Errorf("ExtractMentions(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestDeletedTombstone(t *testing.T) {
	msg := Message{SchemaVersion: 1, Format: MessageFormatMarkdown, Text: "hello", State: MessageActive, Broadcast: true}
	deleted := msg.Deleted()
	if deleted.State != MessageDeleted || deleted.Text != "" || deleted.Broadcast {
		t.Fatalf("unexpected tombstone: %+v", deleted)
	}
	if err := deleted.Validate(); err != nil {
		t.Fatalf("tombstone invalid: %v", err)
	}
	raw, err := Encode(&deleted)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"schemaVersion":1,"format":"brawn.markdown.1","text":"","state":"deleted"}` {
		t.Fatalf("tombstone encoding = %s", raw)
	}
}

func TestNewThreadFields(t *testing.T) {
	fields, err := NewThreadFields(&Inbox{SchemaVersion: 1})
	if err != nil {
		t.Fatal(err)
	}
	off := 0
	seen := map[uint8][]byte{}
	for off < len(fields) {
		n := int(binary.LittleEndian.Uint16(fields[off:]))
		if n < 5 || off+n > len(fields) {
			t.Fatalf("bad field length %d at %d", n, off)
		}
		id := fields[off+2]
		if fields[off+3] != UpdateSet {
			t.Fatalf("field %d update type = %d", id, fields[off+3])
		}
		if fields[off+4] != 0 {
			t.Fatalf("field %d encryption level = %d", id, fields[off+4])
		}
		seen[id] = fields[off+5 : off+n]
		off += n
	}
	if off != len(fields) {
		t.Fatalf("trailing bytes")
	}
	if string(seen[ThreadFieldBody]) != `{"schemaVersion":1}` {
		t.Fatalf("body field = %s", seen[ThreadFieldBody])
	}
	if string(seen[ThreadFieldType]) != TypeInbox {
		t.Fatalf("type field = %s", seen[ThreadFieldType])
	}
}

func TestLinkFields(t *testing.T) {
	fields, err := ChannelMemberLinkFields(ChannelRoleMember, NotifyMentions)
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) == 0 {
		t.Fatal("empty fields")
	}
	if _, err := ChannelMemberLinkFieldsAt(ChannelRoleMember, NotifyAll, "2026-12-24T12:00:00Z"); err != nil {
		t.Fatalf("valid joinedAt rejected: %v", err)
	}
	if _, err := ChannelMemberLinkFieldsAt(ChannelRoleMember, NotifyAll, "today"); err == nil {
		t.Fatal("invalid joinedAt accepted")
	}
	if _, err := ChannelMemberLinkFields("owner", NotifyAll); err == nil {
		t.Fatal("unknown role accepted")
	}
	if _, err := ChannelMemberLinkFields(ChannelRoleMember, "sometimes"); err == nil {
		t.Fatal("unknown notify accepted")
	}
	if _, err := ReadMarkerLinkFields("2026-12-22T12:00:00Z", "9001"); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadMarkerLinkFields("yesterday", ""); err == nil {
		t.Fatal("non-RFC3339 timestamp accepted")
	}
	if _, err := EncodeFields(Field{ID: 1, UpdateType: 99}); err == nil {
		t.Fatal("unknown update type accepted")
	}
}

func TestValidateParent(t *testing.T) {
	channels := mustJSON(t, &Directory{SchemaVersion: 1, Kind: DirectoryChannels})
	members := mustJSON(t, &Directory{SchemaVersion: 1, Kind: DirectoryMembers})
	notifs := mustJSON(t, &Directory{SchemaVersion: 1, Kind: DirectoryNotifications})

	valid := []struct {
		parentType string
		parentBody []byte
		childType  string
	}{
		{TypeOrg, nil, TypeDirectory},
		{TypeDirectory, channels, TypeChannel},
		{TypeDirectory, members, TypeMember},
		{TypeDirectory, notifs, TypeInbox},
		{TypeChannel, nil, TypeMessage},
		{TypeMessage, nil, TypeMessage},
		{TypeInbox, nil, TypeNotification},
	}
	for _, tc := range valid {
		if err := ValidateParent(tc.parentType, tc.parentBody, tc.childType); err != nil {
			t.Errorf("valid parent %s -> %s rejected: %v", tc.parentType, tc.childType, err)
		}
	}
	invalid := []struct {
		parentType string
		parentBody []byte
		childType  string
	}{
		{TypeOrg, nil, TypeOrg},
		{TypeMessage, nil, TypeOrg},
		{TypeOrg, nil, TypeChannel},
		{TypeChannel, nil, TypeChannel},
		{TypeDirectory, channels, TypeMember},
		{TypeDirectory, members, TypeChannel},
		{TypeDirectory, notifs, TypeMessage},
		{TypeMember, nil, TypeMessage},
		{TypeChannel, nil, TypeNotification},
		{TypeInbox, nil, TypeChannel},
	}
	for _, tc := range invalid {
		if err := ValidateParent(tc.parentType, tc.parentBody, tc.childType); err == nil {
			t.Errorf("invalid parent %s -> %s accepted", tc.parentType, tc.childType)
		}
	}
}

func mustJSON(t *testing.T, body Body) []byte {
	t.Helper()
	raw, err := Encode(body)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
