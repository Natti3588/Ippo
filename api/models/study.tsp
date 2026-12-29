using Http;

namespace Ippo;

@doc("学習の記録の状態")
model StudySummary {
  @doc("今日の学習記録があるかどうか")
  studiedToday: boolean;

  @doc("連続学習日数。 今日まだ学習記録がなくても、昨日が学習日なら数は残る")
  currentStreak: int32;

  @doc("最長連続学習日数")
  longestStreak: int32;

  @doc("累計学習日数。 0 に戻ることはない")
  @minValue(0)
  totalDays: int32;
}

@doc("今週のランキング")
model WeeklyRanking {
  @doc("今週の月曜（日本時間）")
  weekStart: plainDate;

  @doc("今週の日曜（日本時間）")
  weekEnd: plainDate;

  @doc("今週学習した学習者の上位 100 人。 順位の順に並ぶ。 自分が 100 人に入っていなければ、最後に自分の行を足す。 誰もいなければ空")
  @maxItems(101)
  entries: RankingEntry[];
}

@doc("ランキングの1行")
model RankingEntry {
  @doc("順位。 週間学習日数が同じなら同じ順位で、次の順位は同じ人数分だけ飛ぶ")
  @minValue(1)
  rank: int32;

  @doc("表示名")
  displayName: string;

  @doc("週間学習日数。 今週（月曜から日曜）に学習した日数")
  @minValue(1)
  @maxValue(7)
  weeklyDays: int32;

  @doc("累計学習日数")
  @minValue(1)
  totalDays: int32;

  @doc("見ている本人の行かどうか。 未ログインなら false")
  isMe: boolean;
}
