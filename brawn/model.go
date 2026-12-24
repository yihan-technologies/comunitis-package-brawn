package brawn

import "fmt"

// ValidateParent checks whether a child content type may hang from a parent
// content type in the Brawn containment tree. parentBody is only inspected when
// parentType is a directory, because directory kind determines what it holds.
//
// The server does not enforce this rule: the helper/client checks it before
// creating child links. Org is the single root and therefore never has a parent.
func ValidateParent(parentType string, parentBody []byte, childType string) error {
	if !IsContentType(childType) {
		return &UnsupportedContentTypeError{ContentType: childType}
	}
	switch childType {
	case TypeOrg:
		return fmt.Errorf("brawn: %s is the root and cannot have a parent", TypeOrg)
	case TypeDirectory:
		if parentType != TypeOrg {
			return fmt.Errorf("brawn: directory parent must be %s, got %s", TypeOrg, displayType(parentType))
		}
		return nil
	case TypeChannel, TypeMember, TypeInbox:
		if parentType != TypeDirectory {
			return fmt.Errorf("brawn: %s must be inside a directory, got parent %s", childType, displayType(parentType))
		}
		dir, err := Decode(TypeDirectory, parentBody)
		if err != nil {
			return fmt.Errorf("brawn: decode parent directory: %w", err)
		}
		want := DirectoryMembers
		switch childType {
		case TypeChannel:
			want = DirectoryChannels
		case TypeInbox:
			want = DirectoryNotifications
		}
		if dir.(*Directory).Kind != want {
			return fmt.Errorf("brawn: %s must be inside the %q directory, got %q", childType, want, dir.(*Directory).Kind)
		}
		return nil
	case TypeMessage:
		if parentType != TypeChannel && parentType != TypeMessage {
			return fmt.Errorf("brawn: %s parent must be %s or %s, got %s", TypeMessage, TypeChannel, TypeMessage, displayType(parentType))
		}
		return nil
	case TypeNotification:
		if parentType != TypeInbox {
			return fmt.Errorf("brawn: %s parent must be %s, got %s", TypeNotification, TypeInbox, displayType(parentType))
		}
		return nil
	default:
		return &UnsupportedContentTypeError{ContentType: childType}
	}
}

func displayType(contentType string) string {
	if contentType == "" {
		return "(empty)"
	}
	return contentType
}
