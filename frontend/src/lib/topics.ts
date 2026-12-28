/**
 * 掲示板への行き先。すべてのトピックの投稿一覧を指す。
 *
 * 以前は GET /posts が無く、投稿一覧は必ずトピックに属していたので、
 * 先頭のトピックを「既定の掲示板」として選んでいた。そのためトピックの
 * 取得を待つ必要があり、取れるまでリンクを出せなかった。
 *
 * いまは「すべて」の一覧があるので、トピックに依存しない固定の行き先になる。
 * 待つものが無いので、呼ぶ側はいつでもリンクを出してよい。
 */
export const BOARD_HREF = "/posts";

/** 掲示板の一覧の URL を作る。topic を渡さなければ、すべてのトピックの一覧になる。 */
export function boardHref({ topic, sort, page }: { topic?: string; sort?: string; page?: number }): string {
  const params = new URLSearchParams();
  if (topic) params.set("topic", topic);
  if (sort) params.set("sort", sort);
  if (page) params.set("page", String(page));
  const query = params.toString();
  return query ? `${BOARD_HREF}?${query}` : BOARD_HREF;
}
