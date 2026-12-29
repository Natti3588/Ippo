using Http;

namespace Ippo;

@route("/me/conversations")
namespace Conversations {
  @summary("自分の会話の一覧を取得する")
  @doc("最後のメッセージが新しい会話から順に 100 件まで返す。 1通もなければ空")
  @get
  @useAuth(SessionAuth)
  op list():
    | ConversationSummary[]
    | UnauthorizedProblem
    | InternalServerErrorProblem;

  @doc("未読がある会話の数を取得する")
  @route("unread-count")
  @get
  @useAuth(SessionAuth)
  op unreadCount():
    | UnreadCount
    | UnauthorizedProblem
    | InternalServerErrorProblem;

  @summary("会話の状態を取得する")
  @doc("まだ1通もない相手でも取得できる。 自分を指定すると 400")
  @route("{learnerId}")
  @get
  @useAuth(SessionAuth)
  op get(@path learnerId: uuid):
    | ConversationState
    | BadRequestProblem
    | UnauthorizedProblem
    | NotFoundProblem
    | InternalServerErrorProblem;

  @summary("会話のメッセージを取得する")
  @doc("`before` も `after` も付けなければ、最新の 50 通を返す。 両方付けると 400")
  @route("{learnerId}/messages")
  @get
  @useAuth(SessionAuth)
  op listMessages(@path learnerId: uuid, ...ListMessagesQuery):
    | MessagePage
    | BadRequestProblem
    | UnauthorizedProblem
    | NotFoundProblem
    | InternalServerErrorProblem;

  @summary("メッセージを送る")
  @doc("送れない状態のときは 403。 最初の1通で会話ができる")
  @route("{learnerId}/messages")
  @post
  @useAuth(SessionAuth)
  op sendMessage(@path learnerId: uuid, @body request: SendMessageRequest):
    | (CreatedResponse & Body<Message>)
    | BadRequestProblem
    | UnauthorizedProblem
    | ForbiddenProblem
    | NotFoundProblem
    | InternalServerErrorProblem;

  @summary("指定したメッセージまで読んだことにする")
  @doc("すでに読んだところより前のメッセージを指定したときは何も変えない")
  @route("{learnerId}/read")
  @put
  @useAuth(SessionAuth)
  op markRead(@path learnerId: uuid, @body request: MarkReadRequest):
    | NoContentResponse
    | BadRequestProblem
    | UnauthorizedProblem
    | NotFoundProblem
    | InternalServerErrorProblem;
}

@route("/me/blocks")
namespace Blocks {
  @summary("ブロックした学習者の一覧を取得する")
  @doc("ブロックしたのが新しい順に 100 人まで返す。 いなければ空")
  @get
  @useAuth(SessionAuth)
  op list():
    | BlockedLearner[]
    | UnauthorizedProblem
    | InternalServerErrorProblem;

  @summary("学習者をブロックする")
  @doc("すでにブロックしていても 204。 自分を指定すると 400")
  @route("{learnerId}")
  @put
  @useAuth(SessionAuth)
  op add(@path learnerId: uuid):
    | NoContentResponse
    | BadRequestProblem
    | UnauthorizedProblem
    | NotFoundProblem
    | InternalServerErrorProblem;

  @summary("学習者のブロックを解除する")
  @doc("ブロックしていなくても 204")
  @route("{learnerId}")
  @delete
  @useAuth(SessionAuth)
  op remove(@path learnerId: uuid):
    | NoContentResponse
    | BadRequestProblem
    | UnauthorizedProblem
    | InternalServerErrorProblem;
}
