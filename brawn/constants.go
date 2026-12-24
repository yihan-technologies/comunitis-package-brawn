// Package brawn is the stdlib-only contract helper for the Brawn Comunitis
// package. Brawn domain objects are Threads package thread objects (object type
// 3000); this package owns their body codecs, typed-link vocabulary and
// validation rules.
package brawn

// PackageID is the package identifier declared in comunitis-package.json.
const PackageID = "io.comunitis.brawn"

// Threads package references. Brawn does not redeclare these object/link
// types; see io.comunitis.threads.
const (
	// ObjectTypeThread is the Threads package's thread object type.
	ObjectTypeThread uint16 = 3000
	// LinkTypeThreadChild is the Threads package's parent -> child link.
	LinkTypeThreadChild uint16 = 3000
)

// Brawn-owned typed link IDs. IDs 5000-5099 are reserved for Brawn.
const (
	// LinkTypeChannelMember: member thread -> channel thread.
	LinkTypeChannelMember uint16 = 5000
	// LinkTypeContentAuthor: content thread -> member thread.
	LinkTypeContentAuthor uint16 = 5001
	// LinkTypeLike: member thread -> message thread.
	LinkTypeLike uint16 = 5002
	// LinkTypeMention: message thread -> mentioned member thread.
	LinkTypeMention uint16 = 5003
	// LinkTypeNotificationSubject: notification thread -> subject thread.
	LinkTypeNotificationSubject uint16 = 5004
	// LinkTypeNotificationRead: member thread -> notification thread.
	LinkTypeNotificationRead uint16 = 5005
	// LinkTypeReadMarker: member thread -> channel thread.
	LinkTypeReadMarker uint16 = 5006
	// LinkTypeInboxOwner: member thread -> notification inbox thread.
	LinkTypeInboxOwner uint16 = 5007
)

// Link field IDs.
const (
	LinkFieldChannelMemberRole     uint8 = 1
	LinkFieldChannelMemberNotify   uint8 = 2
	LinkFieldChannelMemberJoinedAt uint8 = 3
	LinkFieldReadMarkerAt          uint8 = 1
	LinkFieldReadMarkerThread      uint8 = 2
)

// Brawn content types stored in the Threads object's type field (field 2).
const (
	TypeOrg          = "brawn.org.1"
	TypeDirectory    = "brawn.directory.1"
	TypeChannel      = "brawn.channel.1"
	TypeMember       = "brawn.member.1"
	TypeMessage      = "brawn.message.1"
	TypeInbox        = "brawn.inbox.1"
	TypeNotification = "brawn.notification.1"
)

// Threads object field IDs used by this helper.
const (
	ThreadFieldBody uint8 = 1
	ThreadFieldType uint8 = 2
)

// SchemaVersion is the current body schema version.
const SchemaVersion = 1

// MessageFormatMarkdown identifies the message body format. Message text is
// UTF-8 Markdown; clients own rendering.
const MessageFormatMarkdown = "brawn.markdown.1"

// Directory kinds.
const (
	DirectoryChannels      = "channels"
	DirectoryMembers       = "members"
	DirectoryNotifications = "notifications"
)

// Channel membership roles and notification settings.
const (
	ChannelRoleMember    = "member"
	ChannelRoleModerator = "moderator"

	NotifyAll      = "all"
	NotifyMentions = "mentions"
	NotifyMuted    = "muted"
)

// Message states. Deleted messages remain nodes so replies keep their parent.
const (
	MessageActive  = "active"
	MessageDeleted = "deleted"
)

// Notification kinds, derived from the notification's subject and context.
const (
	NotificationMention = "mention"
	NotificationReply   = "reply"
	NotificationChannel = "channel"
)

// Thread field update types understood by Comunitis.
const (
	UpdateDelete uint8 = 0
	UpdateSet    uint8 = 1
	UpdateAppend uint8 = 2
)

// ContentTypes returns every content type defined by Brawn.
func ContentTypes() []string {
	return []string{
		TypeOrg,
		TypeDirectory,
		TypeChannel,
		TypeMember,
		TypeMessage,
		TypeInbox,
		TypeNotification,
	}
}

// IsContentType reports whether contentType is a Brawn content type.
func IsContentType(contentType string) bool {
	switch contentType {
	case TypeOrg, TypeDirectory, TypeChannel, TypeMember, TypeMessage, TypeInbox, TypeNotification:
		return true
	default:
		return false
	}
}

// LinkTypes returns every typed link defined by Brawn.
func LinkTypes() []uint16 {
	return []uint16{
		LinkTypeChannelMember,
		LinkTypeContentAuthor,
		LinkTypeLike,
		LinkTypeMention,
		LinkTypeNotificationSubject,
		LinkTypeNotificationRead,
		LinkTypeReadMarker,
		LinkTypeInboxOwner,
	}
}
