package domain

import "testing"

func TestSendConditionsRestriction(t *testing.T) {
	tests := []struct {
		name       string
		conditions SendConditions
		want       SendRestriction
	}{
		{"まだ誰も送っていない", SendConditions{}, SendAllowed},
		{"相手からだけ届いている", SendConditions{SentByPartner: true}, SendAllowed},
		{"2人とも送った", SendConditions{SentByMe: true, SentByPartner: true}, SendAllowed},
		{"返事待ち", SendConditions{SentByMe: true}, SendAwaitingReply},
		{"自分がブロックした", SendConditions{Blocking: true}, SendBlocking},
		{"自分のブロックは返事待ちより先", SendConditions{Blocking: true, SentByMe: true}, SendBlocking},
		{"2人ともブロックした", SendConditions{Blocking: true, BlockedByPartner: true}, SendBlocking},
		{"相手がブロックした", SendConditions{BlockedByPartner: true}, SendUnavailable},
		{"返事待ちは相手のブロックより先", SendConditions{BlockedByPartner: true, SentByMe: true}, SendAwaitingReply},
		{"やり取りのあとに相手がブロックした", SendConditions{BlockedByPartner: true, SentByMe: true, SentByPartner: true}, SendUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.conditions.Restriction(); got != tt.want {
				t.Errorf("Restriction() = %q, want %q", got, tt.want)
			}
		})
	}
}
