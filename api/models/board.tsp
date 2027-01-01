using Http;

namespace Ippo;

@format("uuid")
scalar uuid extends string;

@doc("投稿を分類するカテゴリ")
model Topic {
  @doc("URLに使う識別子")
  slug: string;

  @doc("表示名")
  name: string;
}

@doc("トピックに書き込む投稿")
model Post {
  id: uuid;

  @doc("タイトル")
  title: string;

  @doc("本文")
  body: string;

  @doc("投稿者の利用者ID。 プロフィールへのリンクに使う。 未ログインなら無い")
  authorId?: uuid;

  @doc("投稿者の名前")
  authorName: string;

  @doc("いいねの数")
  likeCount: int32;

  @doc("この投稿に付いたコメントの総数")
  @minValue(0)
  commentCount: int32;

  @doc("自分がいいねを押したかどうか。 未ログインなら false")
  likedByMe: boolean;

  @doc("自分の投稿かどうか。 true のときだけ編集と削除ができる。 未ログインなら false")
  isMine: boolean;

  @doc("投稿日時（UTC）")
  createdAt: utcDateTime;

  @doc("最後に編集した日時（UTC）。 一度も編集していなければ無い")
  updatedAt?: utcDateTime;

  @doc("その投稿が属するトピック。 詳細ページから一覧へ戻るために使う")
  topic: Topic;
}

@doc("一覧に並べる投稿。 本文は先頭200文字までしか含まない")
model PostSummary {
  id: uuid;

  @doc("タイトル。 100文字に制限しているため、一覧でも全文を返す")
  title: string;

  @doc("本文の先頭200文字。 truncated が true なら続きがある")
  bodyPreview: string;

  @doc("本文が200文字を超えて切り詰められたかどうか")
  truncated: boolean;

  @doc("本文に画像（![説明](URL) の形）があるかどうか。 先頭200文字より後ろにある画像も含む")
  hasImage: boolean;

  @doc("投稿者の利用者ID。 プロフィールへのリンクに使う。 未ログインなら無い")
  authorId?: uuid;

  @doc("投稿者の名前")
  authorName: string;

  @doc("いいねの数")
  likeCount: int32;

  @doc("この投稿に付いたコメントの総数")
  @minValue(0)
  commentCount: int32;

  @doc("自分がいいねを押したかどうか。 未ログインなら false")
  likedByMe: boolean;

  @doc("自分の投稿かどうか。 true のときだけ編集と削除ができる。 未ログインなら false")
  isMine: boolean;

  @doc("投稿日時（UTC）")
  createdAt: utcDateTime;

  @doc("この投稿が属するトピック。 「すべて」の一覧でどの投稿のトピックかを示すために使う")
  topic: Topic;
}

@doc("投稿一覧の1ページ分。 1ページは10件で固定")
model PostPage {
  @doc("このページの投稿。 最大10件")
  items: PostSummary[];

  @doc("投稿一覧の総ページ数。 1ページ10件で数え、投稿が0件でも1")
  @minValue(1)
  totalPages: int32;
}

@doc("投稿の作成リクエスト")
model CreatePostRequest {
  @doc("投稿先のトピックの `slug`")
  topic: string;

  @minLength(1)
  @maxLength(100)
  title: string;

  @minLength(1)
  @maxLength(15000)
  body: string;
}

@doc("投稿の編集。 決まりは作成と同じ。 トピックは変えられない")
model UpdatePostRequest is OmitProperties<CreatePostRequest, "topic">;

@doc("掲示板の投稿に付いたコメント")
model Comment {
  id: uuid;

  @doc("コメント先の投稿ID")
  postId: uuid;

  @doc("コメントを書いた人の現在の表示名")
  authorName: string;

  @doc("本文。改行を含むプレーンテキスト")
  @minLength(1)
  @maxLength(500)
  body: string;

  @doc("自分が書いたコメントかどうか。未ログインなら false")
  isMine: boolean;

  @doc("作成日時（UTC）")
  createdAt: utcDateTime;

  @doc("最後に編集した日時（UTC）。未編集なら省略する")
  updatedAt?: utcDateTime;
}

@doc("投稿に付いたコメントの1ページ分")
model CommentPage {
  @doc("作成日時の昇順。同時刻ならコメントIDの昇順")
  @maxItems(10)
  items: Comment[];

  @doc("この投稿に付いたコメントの総数")
  @minValue(0)
  totalCount: int32;

  @doc("1ページ10件で数えた総ページ数。コメントが0件でも1")
  @minValue(1)
  totalPages: int32;
}

@doc("コメントの作成リクエスト")
model CreateCommentRequest {
  @doc("前後の空白を取り除いて保存する。空白だけの本文は受け付けない")
  @minLength(1)
  @maxLength(500)
  body: string;
}

@doc("コメントの編集。本文の条件は作成時と同じ")
model UpdateCommentRequest is CreateCommentRequest;

@doc("ソート順")
enum SortOrder {
  popular,
  newest,
  oldest,
}

@doc("投稿一覧のトピックと並び順とページ")
model ListPostsQuery {
  @doc("絞り込むトピックの `slug`。 付けなければ、すべてのトピックの投稿を返す")
  @query
  topic?: string;

  @doc("投稿一覧の並び順")
  @query
  sort?: SortOrder = SortOrder.popular;

  @doc("ページ番号（1始まり・1ページ10件）。 totalPages を超えると items は空になる")
  @minValue(1)
  @query
  page?: int32 = 1;
}
