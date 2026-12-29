using Http;

namespace Ippo;

@route("/topics")
namespace Topics {
  @doc("トピックの一覧を取得する")
  @get
  op list(): Topic[] | InternalServerErrorProblem;
}

@route("/posts")
namespace Posts {
  @summary("投稿の一覧を取得する")
  @doc("指定された並び順で10件ずつ返す。 既定は、すべてのトピックの人気順の1ページ目。 存在しないトピックなら 400")
  @get
  @useAuth(NoAuth | SessionAuth)
  op list(...ListPostsQuery):
    | PostPage
    | BadRequestProblem
    | InternalServerErrorProblem;

  @summary("投稿を作成する")
  @doc("存在しないトピックなら 400。 送信する JSON 全体が 256 KiB を超えると 413 を返す")
  @post
  @useAuth(SessionAuth)
  op create(@body request: CreatePostRequest):
    | (CreatedResponse & Body<Post>)
    | BadRequestProblem
    | UnauthorizedProblem
    | ContentTooLargeProblem
    | InternalServerErrorProblem;

  @doc("投稿を1件取得する。 本文は全文を返す")
  @route("{postId}")
  @get
  @useAuth(NoAuth | SessionAuth)
  op get(@path postId: uuid):
    | Post
    | BadRequestProblem
    | NotFoundProblem
    | InternalServerErrorProblem;

  @doc("自分の投稿のタイトルと本文を書き換える。いいねはそのまま残る。送信する JSON 全体が 256 KiB を超えると 413 を返す。")
  @route("{postId}")
  @put
  @useAuth(SessionAuth)
  op update(@path postId: uuid, @body request: UpdatePostRequest):
    | Post
    | BadRequestProblem
    | UnauthorizedProblem
    | ForbiddenProblem
    | NotFoundProblem
    | ContentTooLargeProblem
    | InternalServerErrorProblem;

  @doc("自分の投稿を削除する。いいねとコメントも一緒に消える")
  @route("{postId}")
  @delete
  @useAuth(SessionAuth)
  op remove(@path postId: uuid):
    | NoContentResponse
    | BadRequestProblem
    | UnauthorizedProblem
    | ForbiddenProblem
    | NotFoundProblem
    | InternalServerErrorProblem;

  @doc("投稿のコメントを古い順に10件ずつ取得する。投稿が存在しない場合は404を返す")
  @route("{postId}/comments")
  @get
  @useAuth(NoAuth | SessionAuth)
  op listComments(
    @path postId: uuid,
    @doc("ページ番号（1始まり）。総ページ数を超えると items は空になる")
    @minValue(1)
    @query page?: int32 = 1,
  ):
    | CommentPage
    | BadRequestProblem
    | NotFoundProblem
    | InternalServerErrorProblem;

  @doc("投稿にコメントする。送信する JSON 全体が 256 KiB を超えると 413 を返す")
  @route("{postId}/comments")
  @post
  @useAuth(SessionAuth)
  op createComment(@path postId: uuid, @body request: CreateCommentRequest):
    | (CreatedResponse & Body<Comment>)
    | BadRequestProblem
    | UnauthorizedProblem
    | NotFoundProblem
    | ContentTooLargeProblem
    | InternalServerErrorProblem;

  @doc("投稿にいいねをする")
  @route("{postId}/like")
  @put
  @useAuth(SessionAuth)
  op like(@path postId: uuid):
    | NoContentResponse
    | BadRequestProblem
    | UnauthorizedProblem
    | NotFoundProblem
    | InternalServerErrorProblem;

  @doc("いいねを取り消す")
  @route("{postId}/like")
  @delete
  @useAuth(SessionAuth)
  op unlike(@path postId: uuid):
    | NoContentResponse
    | BadRequestProblem
    | UnauthorizedProblem
    | InternalServerErrorProblem;
}

@route("/comments")
namespace Comments {
  @doc("自分が書いたコメントの本文を編集する。送信する JSON 全体が 256 KiB を超えると 413 を返す")
  @route("{commentId}")
  @put
  @useAuth(SessionAuth)
  op update(@path commentId: uuid, @body request: UpdateCommentRequest):
    | Comment
    | BadRequestProblem
    | UnauthorizedProblem
    | ForbiddenProblem
    | NotFoundProblem
    | ContentTooLargeProblem
    | InternalServerErrorProblem;

  @doc("自分が書いたコメントを削除する。投稿者も他の人のコメントは削除できない")
  @route("{commentId}")
  @delete
  @useAuth(SessionAuth)
  op remove(@path commentId: uuid):
    | NoContentResponse
    | BadRequestProblem
    | UnauthorizedProblem
    | ForbiddenProblem
    | NotFoundProblem
    | InternalServerErrorProblem;
}
