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
