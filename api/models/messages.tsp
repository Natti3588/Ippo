using Http;

namespace Ippo;

@doc("会話の相手")
model ConversationPartner {
  @doc("学習者の ID")
  id: uuid;

  @doc("表示名")
  displayName: string;
}

@doc("会話の一覧の1行")
model ConversationSummary {
  @doc("会話の相手")
  partner: ConversationPartner;

  @doc("最後のメッセージの先頭 100 文字")
  lastMessagePreview: string;

  @doc("最後のメッセージが 100 文字を超えるかどうか")
  truncated: boolean;

  @doc("最後のメッセージを送った時刻")
  lastSentAt: utcDateTime;

  @doc("相手から届いた未読のメッセージがあるかどうか")
  hasUnread: boolean;
}

@doc("未読がある会話の数")
model UnreadCount {
  @doc("未読がある会話の数。 未読のメッセージの数ではない")
  @minValue(0)
  count: int32;
}

@doc("メッセージを送れない理由")
enum SendRestriction {
  @doc("自分が送っていて、相手からまだ1通も届いていない")
  awaitingReply,

  @doc("自分が相手をブロックしている")
  blocking,

  @doc("この相手には送れない")
  unavailable,
}

@doc("会話の状態。 相手と、いま送れるかどうかを表す")
model ConversationState {
  @doc("会話の相手")
  partner: ConversationPartner;

  @doc("いまメッセージを送れるかどうか")
  canSend: boolean;

  @doc("送れない理由。 送れるときは返さない")
  restriction?: SendRestriction;
}

@doc("読むメッセージの範囲。 どちらも付けなければ最新の分を読む")
model ListMessagesQuery {
  @doc("このメッセージより前を読む。 `after` と同時には付けられない")
  @query
  before?: uuid;

  @doc("このメッセージより後を読む。 `before` と同時には付けられない")
  @query
  after?: uuid;
}

@doc("1通のメッセージ")
model Message {
  @doc("メッセージの ID")
  id: uuid;

  @doc("本文")
  body: string;

  @doc("送った時刻")
  sentAt: utcDateTime;

  @doc("自分が送ったメッセージかどうか")
  isMine: boolean;
}

@doc("1回で読むメッセージのまとまり")
model MessagePage {
  @doc("最大 50 通。 古い順に並ぶ。 なければ空")
  @maxItems(50)
  items: Message[];

  @doc("読んだ向きに、まだメッセージがあるかどうか")
  hasMore: boolean;
}

@doc("メッセージの送信")
model SendMessageRequest {
  @doc("本文。 前後の空白を除いて保存する")
  @minLength(1)
  @maxLength(500)
  body: string;
}

@doc("どこまで読んだかの指定")
model MarkReadRequest {
  @doc("画面に最後に表示したメッセージの ID")
  messageId: uuid;
}

@doc("ブロックした学習者")
model BlockedLearner {
  @doc("学習者の ID")
  id: uuid;

  @doc("表示名")
  displayName: string;
}
