using Http;

namespace Ippo;

@doc("学習目標")
model LearningGoal {
  @doc("学習目標の識別子。 選んだ目標の保存に使う")
  slug: string;

  @doc("画面に表示する名前")
  name: string;
}

@doc("自分の学習目標と自己紹介")
model MyProfile {
  @doc("選んだ学習目標。 `GET /goals` と同じ順に並ぶ。 選んでいなければ空")
  goals: LearningGoal[];

  @doc("自己紹介。 書いていなければ空文字")
  bio: string;
}

@doc("学習目標と自己紹介の変更")
model UpdateMyProfileRequest {
  @doc("選ぶ学習目標の `slug`。 空なら、どれも選んでいない状態にする")
  @maxItems(7)
  goals: string[];

  @doc("自己紹介。 前後の空白を除いて保存する。 空文字なら、書いていない状態にする")
  @maxLength(500)
  bio: string;
}

@doc("ユーザー検索の一覧の1行")
model LearnerSummary {
  @doc("学習者の ID")
  id: uuid;

  @doc("表示名")
  displayName: string;

  @doc("その学習者が選んだ学習目標のすべて。 `GET /goals` と同じ順に並ぶ")
  goals: LearningGoal[];

  @doc("自己紹介の先頭 100 文字")
  bioPreview: string;

  @doc("自己紹介が 100 文字を超えるかどうか")
  truncated: boolean;
}

@doc("ユーザー検索の結果の1ページ分")
model LearnerPage {
  @doc("1ページに最大 10 人。 最後に学習記録を付けた日が新しい順に並ぶ。 いなければ空")
  @maxItems(10)
  items: LearnerSummary[];

  @doc("総ページ数。 1人もいなくても 1")
  @minValue(1)
  totalPages: int32;
}

@doc("ユーザー検索の条件")
model SearchLearnersQuery {
  @doc("探す学習目標の `slug`")
  @query
  goal: string;

  @doc("ページ番号。 1 から始まる。 範囲外なら items は空")
  @minValue(1)
  @query
  page?: int32 = 1;
}

@doc("学習者のプロフィール")
model LearnerProfile {
  @doc("学習者の ID")
  id: uuid;

  @doc("表示名")
  displayName: string;

  @doc("選んだ学習目標。 `GET /goals` と同じ順に並ぶ。 選んでいなければ空")
  goals: LearningGoal[];

  @doc("自己紹介。 書いていなければ空文字")
  bio: string;

  @doc("連続学習日数。 今日まだ学習記録がなくても、昨日が学習日なら数は残る")
  @minValue(0)
  currentStreak: int32;

  @doc("累計学習日数")
  @minValue(0)
  totalDays: int32;

  @doc("見ている学習者自身のプロフィールかどうか")
  isMe: boolean;

  @doc("見ている学習者が、この学習者をブロックしているかどうか")
  blocking: boolean;
}
