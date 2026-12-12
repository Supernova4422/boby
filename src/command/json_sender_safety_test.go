package command

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/BKrajancic/boby/m/v2/src/service"
	"github.com/BKrajancic/boby/m/v2/src/service/demoservice"
)

func TestJSONSenderNonStringValuesDoNotPanic(t *testing.T) {
	payload := `{"count": 42, "active": true, "missing": null, "nested": {"a": 1}, "url": 123}`
	getter := func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(payload)), nil
	}

	cfg := JSONGetterConfig{
		Grouped: true,
		URL:     "https://example.com",
		Message: JSONCapture{
			Title:       FieldCapture{Template: "Count: %s", Selectors: []string{"count"}},
			Body:        FieldCapture{Template: "Active: %s", Selectors: []string{"active"}},
			URLSelector: "url",
		},
		Fields: []JSONCapture{
			{
				Title: FieldCapture{Template: "Null"},
				Body:  FieldCapture{Template: "%s", Selectors: []string{"missing"}, ErrorMsg: "fallback"},
			},
			{
				Title: FieldCapture{Template: "Nested"},
				Body:  FieldCapture{Template: "%s", Selectors: []string{"nested"}, ErrorMsg: "nested-fallback"},
			},
		},
	}

	cmd, err := cfg.Command(getter)
	if err != nil {
		t.Fatal(err)
	}

	sender := demoservice.DemoSender{}
	conv := service.Conversation{ServiceID: sender.ID(), ConversationID: "0"}
	if err := cmd.Exec(conv, service.User{}, nil, nil, sender.SendMessage); err != nil {
		t.Fatal(err)
	}

	msg, _ := sender.PopMessage()
	if msg.Title != "Count: 42" || msg.Description != "Active: true" {
		t.Fatalf("unexpected message: %+v", msg)
	}
	if len(msg.Fields) != 2 || msg.Fields[0].Value != "fallback" || msg.Fields[1].Value != "nested-fallback" {
		t.Fatalf("unexpected fields: %+v", msg.Fields)
	}
}

func TestJSONSenderReportsFetchAndParseErrors(t *testing.T) {
	cfg := JSONGetterConfig{
		Grouped: true,
		URL:     "https://example.com",
	}

	for name, getter := range map[string]JSONGetter{
		"fetch error": func(string) (io.ReadCloser, error) {
			return nil, errors.New("network down")
		},
		"invalid json": func(string) (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader("{bad json")), nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			cmd, err := cfg.Command(getter)
			if err != nil {
				t.Fatal(err)
			}
			sender := demoservice.DemoSender{}
			conv := service.Conversation{ServiceID: sender.ID(), ConversationID: "0"}
			if err := cmd.Exec(conv, service.User{}, nil, nil, sender.SendMessage); err != nil {
				t.Fatal(err)
			}
			if sender.IsEmpty() {
				t.Fatalf("expected error reply message for %s", name)
			}
			msg, _ := sender.PopMessage()
			if msg.Title != "Error" {
				t.Fatalf("expected Error title, got %q", msg.Title)
			}
		})
	}
}

func TestTokenMakerSizeBounds(t *testing.T) {
	tmOverflow := TokenMaker{Type: "MD5", Size: 100, Suffix: "!"}
	if got := tmOverflow.MakeToken("abc"); len(got) != 33 {
		t.Fatalf("expected clamped 32-char MD5 + suffix, got len %d (%q)", len(got), got)
	}
	tmNeg := TokenMaker{Type: "MD5", Size: -5, Suffix: "!"}
	if got := tmNeg.MakeToken("abc"); got != "!" {
		t.Fatalf("expected just suffix for negative size, got %q", got)
	}
}
