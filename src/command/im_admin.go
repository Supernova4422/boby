package command

import (
	"github.com/Supernova4422/boby/src/service"
	"github.com/Supernova4422/boby/src/storage"
)

// ImAdmin will let a sender know if they are an admin (CheckAdmin returns true).
func ImAdmin(sender service.Conversation, user service.User, msg []interface{}, storage *storage.Storage, sink func(service.Conversation, service.Message) error) error {
	if sender.Admin {
		return sink(sender, service.Message{Description: "You are an admin."})
	}

	return sink(sender, service.Message{Description: "You are not an admin."})
}
