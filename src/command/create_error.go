package command

import (
	"errors"

	"github.com/BKrajancic/boby/m/v2/src/service"
	"github.com/BKrajancic/boby/m/v2/src/storage"
)

// CreateError will return an error when invoked by an admin.
func CreateError(sender service.Conversation, user service.User, msg []interface{}, storage *storage.Storage, sink func(service.Conversation, service.Message) error) error {
	if !sender.Admin {
		return nil
	}
	return errors.New("error created for testing purposes")
}
