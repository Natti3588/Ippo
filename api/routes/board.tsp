using Http;

namespace Ippo;

@route("/topics")
namespace Topics {
  @doc("トピックの一覧を取得する")
  @get
  op list(): Topic[] | InternalServerErrorProblem;

  @doc("トピックの投稿を、指定された並び順で10件ずつ取得する。 既定は人気順の1ページ目")
  @route("{slug}/posts")
  @get
  @useAuth(NoAuth | SessionAuth)
  op listPosts(@path slug: string, ...ListPostsQuery):
    | PostPage
    | BadRequestProblem
    | NotFoundProblem
    | InternalServerErrorProblem;

  @doc("トピックに投稿する。送信する JSON 全体が 256 KiB を超えると 413 を返す。")
  @route("{slug}/posts")
  @post
  @useAuth(SessionAuth)
  op createPost(@path slug: string, @body request: CreatePostRequest):
    | (CreatedResponse & Body<Post>)
    | BadRequestProblem
    | UnauthorizedProblem
    | NotFoundProblem
    | ContentTooLargeProblem
    | InternalServerErrorProblem;
}

@route("/posts")
namespace Posts {
  @doc("すべてのトピックの投稿を、指定された並び順で10件ずつ取得する。 既定は人気順の1ページ目")
  @get
  @useAuth(NoAuth | SessionAuth)
  op list(...ListPostsQuery):
    | PostPage
    | BadRequestProblem
    | InternalServerErrorProblem;

  @doc("投稿を1件取得する。 本文は全文を返す")
  @route("{postId}")
  @get
  @useAuth(NoAuth | SessionAuth)
  op get(@path postId: uuid):
    | Post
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
    | UnauthorizedProblem
    | NotFoundProblem
    | InternalServerErrorProblem;

  @doc("いいねを取り消す")
  @route("{postId}/like")
  @delete
  @useAuth(SessionAuth)
  op unlike(@path postId: uuid):
    | NoContentResponse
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
