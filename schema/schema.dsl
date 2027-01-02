# Brawn package schema.
#
# Brawn does not declare its own object type. Every domain object is a Threads
# thread (object 3000) whose body and type identify the Brawn content. The
# parent -> child containment tree uses the Threads package's child link 3000.
#
# Brawn adds typed links for peer/state relationships. Typed links are used
# instead of Threads' generic connected link 3001 because that link is unique
# per ordered thread pair and allows one relationship type per pair. A member
# must be able to author a message and be mentioned by it, or like it, at the
# same time.
#
# Link IDs 5000-5099 are reserved for Brawn. Link fields carry relationship
# metadata; link field validation is enforced by the Brawn helper and clients.
# Link types must be > 7 and must not be 6.

# 5000: member thread -> channel thread.
link.enable: 5000 | 1 | brawn.channel.member | 0 | 0 | 3000 | 3000
link.field.enable: 5000 | 1 | role | 5 | 0 | 0
link.field.enable: 5000 | 2 | notify | 5 | 0 | 0
link.field.enable: 5000 | 3 | joinedAt | 5 | 0 | 0

# 5001: content thread (channel, message, reply) -> member thread.
link.enable: 5001 | 1 | brawn.content.author | 0 | 0 | 3000 | 3000

# 5002: member thread -> message thread. One reaction per member and message.
# Field 1 carries the reaction emoji; legacy links without it mean a default like.
link.enable: 5002 | 1 | brawn.like | 0 | 0 | 3000 | 3000
link.field.enable: 5002 | 1 | reaction | 5 | 0 | 0

# 5003: message thread -> mentioned member thread.
link.enable: 5003 | 1 | brawn.mention | 0 | 0 | 3000 | 3000

# 5004: notification thread -> the message/reply/channel it refers to.
link.enable: 5004 | 1 | brawn.notification.subject | 0 | 0 | 3000 | 3000

# 5005: member thread -> notification thread. Presence marks it read.
link.enable: 5005 | 1 | brawn.notification.read | 0 | 0 | 3000 | 3000

# 5006: member thread -> channel thread. Holds this member's read position.
link.enable: 5006 | 1 | brawn.read.marker | 0 | 0 | 3000 | 3000
link.field.enable: 5006 | 1 | lastReadAt | 5 | 0 | 0
link.field.enable: 5006 | 2 | lastReadThread | 5 | 0 | 0

# 5007: member thread -> that member's notification inbox thread.
link.enable: 5007 | 1 | brawn.inbox.owner | 0 | 0 | 3000 | 3000

# 5008: member thread -> org root thread. Presence makes the account a
# workspace member; the role field is owner | admin | member | guest.
# Resource-policy expressions read this link to decide workspace capabilities.
link.enable: 5008 | 1 | brawn.workspace.member | 0 | 0 | 3000 | 3000
link.field.enable: 5008 | 1 | role | 5 | 0 | 0

# 5009: member thread -> Comunitis account object (type 2). This binds the
# public-key identity to the profile thread used by policy expressions.
link.enable: 5009 | 1 | brawn.member.account | 0 | 0 | 3000 | 2

# Peer/state links must be removable: unlike, leave a channel, mark unread,
# remove a mention on edit, change a read marker, and clear stale notifications.
# Threads child links are not deletable and Brawn never removes them.
link.deletable: 5000 | 1
link.deletable: 5001 | 1
link.deletable: 5002 | 1
link.deletable: 5003 | 1
link.deletable: 5004 | 1
link.deletable: 5005 | 1
link.deletable: 5006 | 1
link.deletable: 5007 | 1
link.deletable: 5008 | 1

# Permissions are granted on Threads object 3000. Member gets ordinary chat
# abilities plus personal update/delete on objects that member created.
# Admin gets all permissions on thread objects. Public roles are the optional
# workspace baseline bound to account 0 (everyone) by an owner.
permission.role.enable: pkg:io.comunitis.brawn:owner | 3000 | 0 | 0 | 0 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:admin | 3000 | 0 | 0 | 0 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:member | 3000 | 0 | 0 | 1 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:member | 3000 | 0 | 0 | 4 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:member | 3000 | 0 | 0 | 5 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:member | 3000 | 0 | 0 | 9 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:guest | 3000 | 0 | 0 | 1 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:guest | 3000 | 0 | 0 | 4 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:guest | 3000 | 0 | 0 | 5 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:channel_moderator | 3000 | 0 | 0 | 0 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:channel_member | 3000 | 0 | 0 | 1 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:channel_member | 3000 | 0 | 0 | 4 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:channel_member | 3000 | 0 | 0 | 5 | 0 | 0
# Public roles are safe to bind to account 0. The policy expressions restrict
# what each baseline can touch; these static grants only permit creates/links
# that the policy then gates.
permission.role.enable: pkg:io.comunitis.brawn:public_reader | 3000 | 0 | 0 | 1 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:public_reader | 3000 | 0 | 0 | 4 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:public_reader | 3000 | 0 | 0 | 5 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:public | 3000 | 0 | 0 | 1 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:public | 3000 | 0 | 0 | 4 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:public | 3000 | 0 | 0 | 5 | 0 | 0

# Profile pictures and other Brawn-owned CFP files (type 8 manifests).
# Workspace members can upload files for their own profile; viewers can read
# the manifest/parts needed to render profile pictures.
permission.role.enable: pkg:io.comunitis.brawn:owner | 8 | 0 | 0 | 1 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:owner | 8 | 0 | 0 | 5 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:admin | 8 | 0 | 0 | 1 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:admin | 8 | 0 | 0 | 5 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:member | 8 | 0 | 0 | 1 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:member | 8 | 0 | 0 | 5 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:guest | 8 | 0 | 0 | 1 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:guest | 8 | 0 | 0 | 5 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:public_reader | 8 | 0 | 0 | 5 | 0 | 0
permission.role.enable: pkg:io.comunitis.brawn:public | 8 | 0 | 0 | 5 | 0 | 0
