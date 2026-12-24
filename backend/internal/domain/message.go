package domain

import "time"

// ConversationPartner は会話の相手を表す。
type ConversationPartner struct {
	Id          string
	DisplayName string
}

// ConversationSummary は会話の一覧の1行を表す。
type ConversationSummary struct {
	Partner            ConversationPartner
	LastMessagePreview string
	Truncated          bool
	LastSentAt         time.Time
	HasUnread          bool
}

type Message struct {
	Id       string
	SenderID string
	Body     string
	SentAt   time.Time
}

// MessagePage は1回で読むメッセージのまとまりを表す。Items は古い順に並ぶ。
type MessagePage struct {
	Items   []Message
	HasMore bool
}

type BlockedLearner struct {
	Id          string
	DisplayName string
}

// SendRestriction はメッセージを送れない理由を表す。送れるときは SendAllowed。
type SendRestriction string

const (
	SendAllowed       SendRestriction = ""
	SendBlocking      SendRestriction = "blocking"
	SendAwaitingReply SendRestriction = "awaitingReply"
	SendUnavailable   SendRestriction = "unavailable"
)

// SendConditions はメッセージを送れるかどうかを決める材料を表す。
type SendConditions struct {
	Blocking         bool // 自分が相手をブロックしている
	BlockedByPartner bool // 相手が自分をブロックしている
	SentByMe         bool // 自分がこの会話で1通以上送った
	SentByPartner    bool // 相手がこの会話で1通以上送った
}

// Restriction は送れない理由を1つだけ返す。
// 返事待ちを相手のブロックより先に見て、ブロックされたことを伝わりにくくする。
func (c SendConditions) Restriction() SendRestriction {
	switch {
	case c.Blocking:
		return SendBlocking
	case c.SentByMe && !c.SentByPartner:
		return SendAwaitingReply
	case c.BlockedByPartner:
		return SendUnavailable
	default:
		return SendAllowed
	}
}

// ConversationState は会話の相手と、いま送れるかどうかを表す。
type ConversationState struct {
	Partner     ConversationPartner
	Restriction SendRestriction
}

// SendRestrictedError は送れない理由があって送信を断ったことを表す。
type SendRestrictedError struct {
	Restriction SendRestriction
}

func (e *SendRestrictedError) Error() string {
	return "message sending restricted: " + string(e.Restriction)
}
