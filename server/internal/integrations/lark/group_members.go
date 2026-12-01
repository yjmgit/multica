package lark

import (
	"fmt"
	"strings"
	"time"
)

// GroupMemberPolicy is an explicit operator grant for the named bots only.
// Membership in a group containing that bot grants use of its execution identity,
// never a Multica login or workspace membership.
//
// EDN customization: a single "*" entry opens group-member access for ALL bots
// (current and future) without having to list each App ID.
type GroupMemberPolicy struct {
	AppIDs  map[string]bool
	All     bool
	IdleTTL time.Duration
	// BotSenders also accepts group messages sent by another bot, but only when
	// that message explicitly @-mentions this bot (e.g. a PM Agent handing a
	// task to an execution agent). A bot's own messages and bot chatter that
	// does not address this bot are still dropped. The answer to a bot's
	// message does not @-mention that bot (replyMentionID), otherwise two
	// agents would keep addressing each other.
	// Opt-in via MULTICA_LARK_GROUP_BOT_SENDERS.
	BotSenders bool
}

// ParseGroupBotSenders reads MULTICA_LARK_GROUP_BOT_SENDERS ("1"/"true"/"yes").
func ParseGroupBotSenders(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func ParseGroupMemberPolicy(appIDs, idleTTL string) (GroupMemberPolicy, error) {
	p := GroupMemberPolicy{AppIDs: make(map[string]bool), IdleTTL: 2 * time.Hour}
	for _, id := range strings.Split(appIDs, ",") {
		switch id = strings.TrimSpace(id); {
		case id == "*":
			p.All = true
		case id != "":
			p.AppIDs[id] = true
		}
	}
	if v := strings.TrimSpace(idleTTL); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 {
			return GroupMemberPolicy{}, fmt.Errorf("MULTICA_LARK_GROUP_SESSION_IDLE_TTL must be a nonnegative duration")
		}
		p.IdleTTL = d
	}
	return p, nil
}

func (p GroupMemberPolicy) Enabled(appID string) bool { return p.All || p.AppIDs[appID] }

// Configured reports whether any bot is enabled, so callers can skip
// decoding the raw event when the policy is off.
func (p GroupMemberPolicy) Configured() bool { return p.All || len(p.AppIDs) > 0 }

func (p GroupMemberPolicy) accepts(inst Installation, msg InboundMessage) bool {
	if !p.Enabled(inst.AppID) || msg.AppID != inst.AppID || msg.ChatType != ChatTypeGroup ||
		msg.ChatID == "" || msg.SenderOpenID == "" || msg.MessageID == "" {
		return false
	}
	switch msg.SenderType {
	case "user":
		return true
	case "app", "bot": // the receive event reports bots as "bot"; the message APIs say "app"
		return p.BotSenders && msg.AddressedToBot && string(msg.SenderOpenID) != inst.BotOpenID
	}
	return false
}
