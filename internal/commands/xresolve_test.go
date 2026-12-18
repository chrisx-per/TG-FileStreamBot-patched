package commands

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/gotd/td/tg"
)

func TestExtractXLinkText(t *testing.T) {
	tests := []struct {
		name   string
		msg    string
		wantID string
	}{
		{
			name:   "video link with query",
			msg:    "https://x.com/example_user/status/1234567890123456789/video/1?s=46",
			wantID: "1234567890123456789",
		},
		{
			name:   "mobile twitter link",
			msg:    "https://mobile.twitter.com/jack/status/20",
			wantID: "20",
		},
		{
			name:   "non x link",
			msg:    "https://example.com/status/123",
			wantID: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, id := extractXLinkText(&tg.Message{Message: tc.msg})
			if id != tc.wantID {
				t.Fatalf("got id %q, want %q", id, tc.wantID)
			}
		})
	}
}

func TestParseFxTwitterResponse(t *testing.T) {
	t.Run("tombstone 404 includes reason and message", func(t *testing.T) {
		body := `{"status":{"type":"tombstone","provider":"twitter","reason":"unavailable","message":"This post is unavailable","id":"1234567890123456789"},"thread":null,"author":null,"code":404}`
		_, _, _, err := parseFxTwitterResponse("1234567890123456789", 404, []byte(body))
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		for _, want := range []string{"api 404", "tombstone", "unavailable", "This post is unavailable"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q missing %q", err.Error(), want)
			}
		}
	})

	t.Run("v2 video with raw_text fallback", func(t *testing.T) {
		body := `{"code":200,"status":{"text":"","raw_text":{"text":"fallback caption"},"author":{"screen_name":"alice"},"media":{"all":[{"type":"video","url":"https://video.twimg.com/a.mp4"}]}}}`
		mp4, sn, text, err := parseFxTwitterResponse("123", 200, []byte(body))
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if mp4 != "https://video.twimg.com/a.mp4" || sn != "alice" || text != "fallback caption" {
			t.Fatalf("got (%q, %q, %q)", mp4, sn, text)
		}
	})
}

func TestParseVxTwitterResponse(t *testing.T) {
	t.Run("sensitive video tweet", func(t *testing.T) {
		body := `{"hasMedia":true,"mediaURLs":["https://video.twimg.com/amplify_video/1234567890/vid/avc1/1280x720/sample.mp4"],"media_extended":[{"type":"video","url":"https://video.twimg.com/amplify_video/1234567890/vid/avc1/1280x720/sample.mp4"}],"possibly_sensitive":true,"text":"sample caption","user_screen_name":"example_user"}`
		mp4, sn, text, err := parseVxTwitterResponse("1234567890123456789", 200, []byte(body))
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if mp4 != "https://video.twimg.com/amplify_video/1234567890/vid/avc1/1280x720/sample.mp4" || sn != "example_user" || text != "sample caption" {
			t.Fatalf("got (%q, %q, %q)", mp4, sn, text)
		}
	})

	t.Run("cloudflare 403", func(t *testing.T) {
		_, _, _, err := parseVxTwitterResponse("123", 403, []byte("<!DOCTYPE html>blocked"))
		if err == nil || !strings.Contains(err.Error(), "http 403") {
			t.Fatalf("expected http 403 error, got %v", err)
		}
	})
}

func TestResolveXVideoFallback(t *testing.T) {
	primary := func(id string) (string, string, string, error) {
		return "", "", "", errors.New("api 404 (tombstone: unavailable)")
	}
	fallback := func(id string) (string, string, string, error) {
		return "https://video.twimg.com/fb.mp4", "example_user", "caption", nil
	}
	mp4, sn, text, err := resolveXVideoWith("1234567890123456789", primary, fallback)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if mp4 != "https://video.twimg.com/fb.mp4" || sn != "example_user" || text != "caption" {
		t.Fatalf("got (%q, %q, %q)", mp4, sn, text)
	}
}

func TestResolveXVideoLive(t *testing.T) {
	id := os.Getenv("X_LIVE_TEST_ID")
	if id == "" {
		t.Skip("set X_LIVE_TEST_ID=<tweetID> to run")
	}
	mp4, sn, text, err := ResolveXVideo(id)
	if err != nil {
		t.Fatalf("ResolveXVideo(%s) failed: %v", id, err)
	}
	t.Logf("RESOLVED author=%s mp4=%s text=%q", sn, mp4, text)
	if mp4 == "" {
		t.Fatal("empty mp4 url")
	}
}
