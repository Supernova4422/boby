package command

import (
	"io"
	"strings"
	"testing"

	"github.com/BKrajancic/boby/m/v2/src/service"
	"github.com/BKrajancic/boby/m/v2/src/service/demoservice"
	"github.com/PuerkitoBio/goquery"
)

func TestSelectorCaptureRandomIncludesLastElement(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader("<html><body><p>first</p><p>second</p></body></html>"))
	if err != nil {
		t.Fatal(err)
	}

	sc := SelectorCapture{
		Template:       "%s",
		Selectors:      []string{"p"},
		HandleMultiple: "Random",
	}

	seenFirst, seenSecond := false, false
	for range 100 {
		val, err := sc.selectorCaptureToString(*doc)
		if err != nil {
			t.Fatal(err)
		}
		if val == "first" {
			seenFirst = true
		}
		if val == "second" {
			seenSecond = true
		}
		if seenFirst && seenSecond {
			break
		}
	}
	if !seenFirst || !seenSecond {
		t.Fatalf("expected Random to pick both elements across trials (seenFirst=%v, seenSecond=%v)", seenFirst, seenSecond)
	}
}

func TestGoQueryHideURLSuppressesURLSuffix(t *testing.T) {
	getter := func(u string) (string, io.ReadCloser, error) {
		return u, io.NopCloser(strings.NewReader("<h1>Hello</h1>")), nil
	}
	cfg := GoQueryScraperConfig{
		URL:       "https://example.com",
		URLSuffix: "?ref=bot",
		HideURL:   true,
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
	if err := cmd.Exec(conv, service.User{}, nil, nil, sender.SendMessage); err != nil {
		t.Fatal(err)
	}
	msg, _ := sender.PopMessage()
	if msg.URL != "" {
		t.Fatalf("expected empty URL when HideURL is true, got %q", msg.URL)
	}
}
