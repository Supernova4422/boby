package command

import (
	"io"
	"strings"
	"testing"

	"github.com/BKrajancic/boby/m/v2/src/service"
	"github.com/BKrajancic/boby/m/v2/src/service/demoservice"
)

func TestGoQueryScraperMultiArgURL(t *testing.T) {
	var requestedURL string
	getter := func(u string) (string, io.ReadCloser, error) {
		requestedURL = u
		return u, io.NopCloser(strings.NewReader("<h1>Hello</h1>")), nil
	}

	cfg := GoQueryScraperConfig{
		Trigger: "multi",
		URL:     "https://example.com/%s/items/%s",
		TitleSelector: SelectorCapture{
			Template: "Title",
		},
		ReplySelector: SelectorCapture{
			Template:  "%s",
			Selectors: []string{"h1"},
		},
	}
	cmd, err := cfg.CommandWithHTMLGetter(getter)
	if err != nil {
		t.Fatal(err)
	}

	sender := demoservice.DemoSender{}
	conv := service.Conversation{ServiceID: sender.ID(), ConversationID: "0"}
	if err := cmd.Exec(conv, service.User{}, []interface{}{"en", "hello world"}, nil, sender.SendMessage); err != nil {
		t.Fatal(err)
	}

	want := "https://example.com/en/items/hello%20world"
	if requestedURL != want {
		t.Fatalf("got URL %q, want %q", requestedURL, want)
	}
}

func TestRegexpScraperMultiArgURL(t *testing.T) {
	var requestedURL string
	getter := func(u string) (string, io.ReadCloser, error) {
		requestedURL = u
		return u, io.NopCloser(strings.NewReader("<h1>Hello</h1>")), nil
	}

	cfg := RegexpScraperConfig{
		Trigger:       "multi",
		URL:           "https://example.com/%s/items/%s",
		TitleTemplate: "Title",
		TitleCapture:  "<h1>(.*)</h1>",
		ReplyCapture:  "<h1>(.*)</h1>",
	}
	cmd, err := cfg.CommandWithHTMLGetter(getter)
	if err != nil {
		t.Fatal(err)
	}

	sender := demoservice.DemoSender{}
	conv := service.Conversation{ServiceID: sender.ID(), ConversationID: "0"}
	if err := cmd.Exec(conv, service.User{}, []interface{}{"tl", "magandang umaga"}, nil, sender.SendMessage); err != nil {
		t.Fatal(err)
	}

	want := "https://example.com/tl/items/magandang%20umaga"
	if requestedURL != want {
		t.Fatalf("got URL %q, want %q", requestedURL, want)
	}
}
