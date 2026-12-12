package command

import (
	"strings"
	"testing"

	"github.com/BKrajancic/boby/m/v2/src/service"
	"github.com/BKrajancic/boby/m/v2/src/service/demoservice"
)

func TestMsgEmpty(t *testing.T) {
	demoSender := demoservice.DemoSender{
		ServiceID: "0",
	}
	testSender := service.User{Name: "Test_User", ServiceID: demoSender.ID()}
	testConversation := service.Conversation{
		ServiceID:      demoSender.ID(),
		ConversationID: "0",
	}

	err := RenderText(
		testConversation,
		testSender,
		[]interface{}{},
		nil,
		demoSender.SendMessage,
	)

	if err != nil {
		t.Fail()
	}
}

func TestRenderTextRejectsLongAndNonStringInput(t *testing.T) {
	demoSender := demoservice.DemoSender{ServiceID: "0"}
	testSender := service.User{Name: "Test_User", ServiceID: demoSender.ID()}
	testConversation := service.Conversation{ServiceID: demoSender.ID(), ConversationID: "0"}

	longInput := strings.Repeat("a", maxRenderInputRunes+1)
	if err := RenderText(testConversation, testSender, []interface{}{longInput}, nil, demoSender.SendMessage); err != nil {
		t.Fatalf("unexpected error for long input: %v", err)
	}
	if demoSender.IsEmpty() {
		t.Fatalf("expected friendly error message for long input")
	}
	_, _ = demoSender.PopMessage()

	if err := RenderText(testConversation, testSender, []interface{}{123}, nil, demoSender.SendMessage); err != nil {
		t.Fatalf("unexpected error for non-string input: %v", err)
	}
	if demoSender.IsEmpty() {
		t.Fatalf("expected friendly error message for non-string input")
	}
}
