package command

import (
	"errors"

	"github.com/Supernova4422/boby/src/service"
	"github.com/Supernova4422/boby/src/storage"
)

// CreateError will return an error when invoked by an admin.
func CreateError(sender service.Conversation, user service.User, msg []interface{}, storage *storage.Storage, sink func(service.Conversation, service.Message) error) error {
	if !sender.Admin {
		return nil
	}
	return errors.New("error created for testing purposes")
}
