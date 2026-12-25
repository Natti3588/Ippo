import { usePathname } from "next/navigation";
import { useEffect, useEffectEvent, useState } from "react";
import useSWR, { unstable_serialize, useSWRConfig } from "swr";
import { api, type MessagePage, type SendRestriction } from "./api";
import { useAuth } from "./auth";
import { ApiError } from "./problem";

// どちらも後ろに利用者の ID を付けてキーにする。人が変わったとき、前の人の会話が残らない
export const CONVERSATIONS_KEY = "/me/conversations";
export const UNREAD_KEY = "/me/conversations/unread-count";

const LIST_INTERVAL = 60_000;
const MESSAGE_INTERVAL = 10_000;

// 4xx は読み直しても変わらないので、通信とサーバーの失敗だけ読み直す
const shouldRetryOnError = (error: unknown) => !(error instanceof ApiError) || error.status >= 500;

export function restrictionText(restriction: SendRestriction): string {
  switch (restriction) {
    case "awaitingReply":
      return "相手から返事が来るまで、次のメッセージは送れません";
    case "blocking":
      return "ブロックしています。解除は相手のプロフィールからできます";
    case "unavailable":
      return "このユーザーにはメッセージを送れません";
  }
}

// ログインが切れていたら未ログインの表示に切り替える。キーが null になり、読み直しも止まる
function useSignOutOnExpired() {
  const { setUser } = useAuth();
  return (error: unknown) => {
    if (error instanceof ApiError && error.status === 401) void setUser(null);
  };
}

// 未読がある会話の数。ログインが切れていても画面は切り替えない。ほかの画面で書きかけの文を消さないため
export function useUnreadCount(): number | undefined {
  const { user } = useAuth();
  const pathname = usePathname();
  const { data, mutate } = useSWR(
    user ? [UNREAD_KEY, user.id] : null,
    () => api.unreadCount(),
    { refreshInterval: LIST_INTERVAL, shouldRetryOnError },
  );

  useEffect(() => {
    void mutate();
  }, [pathname, mutate]);

  return data?.count;
}

export function useConversations() {
  const { user } = useAuth();
  const onError = useSignOutOnExpired();
  return useSWR(
    user ? [CONVERSATIONS_KEY, user.id] : null,
    () => api.conversations(),
    { refreshInterval: LIST_INTERVAL, shouldRetryOnError, onError },
  );
}

// 会話の画面で使う。thread.items は古い順で、thread.hasMore はさらに前のメッセージがあるかどうか
export function useMessageThread(learnerId: string) {
  const { user } = useAuth();
  const { mutate, cache } = useSWRConfig();
  const onError = useSignOutOnExpired();
  // 開くたびに最新の分から読むため、開いた時刻をキーに含める
  const [openedAt] = useState(() => Date.now());

  const { data: state, error: stateError, mutate: refreshState } = useSWR(
    user ? ["conversation", user.id, learnerId, openedAt] : null,
    () => api.conversation(learnerId),
    { revalidateOnFocus: false, revalidateOnReconnect: false, shouldRetryOnError, onError },
  );

  const messagesKey = user ? ["messages", user.id, learnerId, openedAt] : null;

  // いま持っている最後のメッセージより後を読み、後ろに足す
  async function loadNew(): Promise<MessagePage> {
    const current: MessagePage | undefined = cache.get(unstable_serialize(messagesKey))?.data;
    let last = current?.items.at(-1)?.id;
    if (!current || !last) {
      const latest = await api.messages(learnerId);
      if (current && latest.items.length > 0) await refreshState();
      return latest;
    }

    const items = [...current.items];
    let page: MessagePage;
    do {
      page = await api.messages(learnerId, { after: last });
      items.push(...page.items);
      last = items.at(-1)!.id;
    } while (page.hasMore);

    if (items.length === current.items.length) return current;
    await refreshState();
    return { ...current, items };
  }

  const { data: thread, error: threadError, mutate: mutateThread } = useSWR(messagesKey, loadNew, {
    refreshInterval: MESSAGE_INTERVAL,
    shouldRetryOnError,
    onError,
  });

  async function loadOlder() {
    const first = thread?.items[0];
    if (!first) return;
    try {
      const older = await api.messages(learnerId, { before: first.id });
      await mutateThread(
        (current) => current && { items: [...older.items, ...current.items], hasMore: older.hasMore },
        { revalidate: false },
      );
    } catch (error) {
      onError(error);
      throw error;
    }
  }

  async function send(body: string) {
    try {
      await api.sendMessage(learnerId, body);
    } catch (error) {
      onError(error);
      if (error instanceof ApiError && error.status === 403) await refreshState();
      throw error;
    }
    // 送った1通だけを足すと、その前に届いていた相手のメッセージを読み飛ばす。続きから読み直す
    await mutateThread();
  }

  const lastId = thread?.items.at(-1)?.id;
  const markRead = useEffectEvent(async (messageId: string) => {
    if (!user) return;
    try {
      await api.markRead(learnerId, messageId);
      await Promise.all([mutate([UNREAD_KEY, user.id]), mutate([CONVERSATIONS_KEY, user.id])]);
    } catch (error) {
      onError(error);
    }
  });
  useEffect(() => {
    if (lastId) void markRead(lastId);
  }, [lastId]);

  return { state, thread, error: stateError ?? threadError, loadOlder, send };
}
