package command

import (
	"testing"

	"github.com/BKrajancic/boby/m/v2/src/service"
)

func TestCreateErrorRequiresAdmin(t *testing.T) {
	nonAdmin := service.Conversation{ServiceID: "0", ConversationID: "0", Admin: false}
	if err := CreateError(nonAdmin, service.User{}, nil, nil, nil); err != nil {
		t.Fatalf("expected nil error for non-admin, got: %v", err)
	}

	admin := service.Conversation{ServiceID: "0", ConversationID: "0", Admin: true}
	if err := CreateError(admin, service.User{}, nil, nil, nil); err == nil {
		t.Fatalf("expected error for admin, got nil")
	}
}
