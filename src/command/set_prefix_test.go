package command

import (
	"testing"

	"github.com/Supernova4422/boby/src/service"
	"github.com/Supernova4422/boby/src/service/demoservice"
	"github.com/Supernova4422/boby/src/storage"
)

func TestSetPrefix(t *testing.T) {
	tempStorage := storage.GetTempStorage()
	var _storage storage.Storage = &tempStorage
	newPrefix := "#"

	demoSender := demoservice.DemoSender{ServiceID: demoservice.ServiceID}

	guild := service.Guild{ServiceID: demoSender.ServiceID, GuildID: "0"}
	testConversation := service.Conversation{
		ServiceID:      demoSender.ID(),
		ConversationID: "0",
		Admin:          true,
		GuildID:        guild.GuildID,
	}

	testSender := service.User{Name: "Test_User", ServiceID: demoSender.ID()}
	err := SetPrefix(testConversation, testSender, []interface{}{newPrefix}, &_storage, demoSender.SendMessage)
	if err != nil {
		t.Fail()
	}

	prefixResult, ok := _storage.GetGuildValue(guild, "prefix")
	if !ok || prefixResult != newPrefix {
		t.Fail()
	}
}

func TestDontSetPrefix(t *testing.T) {
	tempStorage := storage.GetTempStorage()
	var _storage storage.Storage = &tempStorage
	newPrefix := "#"

	demoSender := demoservice.DemoSender{ServiceID: demoservice.ServiceID}

	guild := service.Guild{ServiceID: demoSender.ServiceID, GuildID: "0"}
	testConversation := service.Conversation{
		ServiceID:      demoSender.ID(),
		ConversationID: "0",
		Admin:          false,
		GuildID:        guild.GuildID,
	}

	testSender := service.User{Name: "Test_User", ServiceID: demoSender.ID()}
	err := SetPrefix(testConversation, testSender, []interface{}{newPrefix}, &_storage, demoSender.SendMessage)
	if err != nil {
		t.Fail()
	}

	prefixResult, ok := _storage.GetGuildValue(guild, "prefix")
	if ok && prefixResult == newPrefix {
		t.Fail()
	}
}
