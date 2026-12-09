package lark

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestTriggerSenderID(t *testing.T) {
	member := []byte(`{"chat_id":"oc_g","member_open_id":"ou_bot"}`)
	for _, tc := range []struct {
		name    string
		binding ChatSessionBinding
		want    string
	}{
		{"person: the recorded reply target", ChatSessionBinding{LastSenderID: pgtype.Text{String: "ou_person", Valid: true}, Config: member}, "ou_person"},
		{"bot in a member session: the member", ChatSessionBinding{LastSenderID: pgtype.Text{String: "", Valid: true}, Config: member}, "ou_bot"},
		{"bot, no sender column: the member", ChatSessionBinding{Config: member}, "ou_bot"},
		{"bot in a topic session: unknown", ChatSessionBinding{Config: []byte(`{"chat_id":"oc_g"}`)}, ""},
		{"plain chat, no config", ChatSessionBinding{}, ""},
		{"bad config", ChatSessionBinding{Config: []byte(`{`)}, ""},
	} {
		if got := triggerSenderID(tc.binding); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
