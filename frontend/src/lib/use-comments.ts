import { useState } from "react";
import useSWR, { useSWRConfig } from "swr";
import { api, type Post, type PostPage } from "./api";
import { showToast } from "./toast";

type Change = { kind: "create"; id: string } | { kind: "delete" };

export function useComments(postId: string, viewer: string | null | undefined) {
  const [page, setPage] = useState(1);
  const [busy, setBusy] = useState(false);
  const [pendingRefresh, setPendingRefresh] = useState<Change | null>(null);
  const { mutate } = useSWRConfig();
  // 利用者ごとに isMine が変わるため、コメント一覧の SWR キーに利用者を含める。
  const key = (p: number) => ["comments", postId, p, viewer];
  const { data, error, mutate: refresh } = useSWR(
    viewer === undefined ? null : key(page),
    () => api.comments(postId, page),
  );

  // 投稿詳細と掲示板一覧は別のキャッシュで管理されるため、両方のコメント件数を更新する。
  async function syncCounts(commentCount: number) {
    await Promise.all([
      mutate<Post>(["post", postId], (post) => post && { ...post, commentCount }, { revalidate: false }),
      mutate<PostPage>(
        (k) => Array.isArray(k) && (k[0] === "posts" || k[0] === "all-posts"),
        (list) => list && {
          ...list,
          items: list.items.map((p) => p.id === postId ? { ...p, commentCount } : p),
        },
        { revalidate: false },
      ),
    ]);
  }

  async function reload(change: Change) {
    try {
      // コメント追加時は最終ページへ移動し、削除後は現在のページが消えた場合のみ前のページに戻る。
      const current = await api.comments(postId, page);
      const target = change.kind === "create" ? current.totalPages : Math.min(page, current.totalPages);
      await refresh(current, { revalidate: false });
      await syncCounts(current.totalCount);
      if (target !== page) {
        const next = await api.comments(postId, target);
        await mutate(key(target), next, { revalidate: false });
      }
      setPage(target);
      setPendingRefresh(null);
      if (change.kind === "create") {
        requestAnimationFrame(() => {
          document.getElementById(`comment-${change.id}`)?.scrollIntoView({ block: "nearest" });
        });
      }
    } catch {
      // 投稿や削除はすでに成功しているため、再取得に失敗した場合は読み取りのみを再試行する。
      setPendingRefresh(change);
    }
  }

  async function run(action: () => Promise<void>) {
    setBusy(true);
    try {
      await action();
    } finally {
      setBusy(false);
    }
  }

  function create(body: string) {
    return run(async () => {
      const comment = await api.createComment(postId, body);
      showToast("コメントを投稿しました");
      await reload({ kind: "create", id: comment.id });
    });
  }

  function update(id: string, body: string) {
    return run(async () => {
      const updated = await api.updateComment(id, body);
      await refresh(
        (current) => current && {
          ...current,
          items: current.items.map((item) => item.id === id ? updated : item),
        },
        { revalidate: false },
      );
      showToast("コメントを更新しました");
    });
  }

  function remove(id: string) {
    return run(async () => {
      await api.deleteComment(id);
      showToast("コメントを削除しました");
      await reload({ kind: "delete" });
    });
  }

  return {
    data, error, page, setPage, busy, create, update, remove,
    refreshFailed: pendingRefresh !== null,
    retry: () => pendingRefresh ? run(() => reload(pendingRefresh)) : refresh(),
  };
}
