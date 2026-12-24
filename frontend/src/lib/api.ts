import type { components, paths } from "./api-types";
import { toApiError } from "./problem";

// 絶対 URL にしない。開発では Next.js の rewrites、本番ではロードバランサがバックエンドへ振り分ける
const BASE = "/api";

// すべての呼び出しがここを通る。credentials を 1 か所で付けるので、画面ごとの付け忘れが起きない
async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    ...init,
    credentials: "include",
    headers: {
      ...(init?.body ? { "Content-Type": "application/json" } : {}),
      ...init?.headers,
    },
  });

  if (!res.ok) {
    throw await toApiError(res);
  }

  // 204 は本文がないので json() を呼べない
  if (res.status === 204) {
    return undefined as T;
  }

  return (await res.json()) as T;
}

type Schemas = components["schemas"];

export type Topic = Schemas["Topic"];
export type PostPage = Schemas["PostPage"];
export type PostSummary = Schemas["PostSummary"];
export type Post = Schemas["Post"];
export type Comment = Schemas["Comment"];
export type CommentPage = Schemas["CommentPage"];
export type CurrentUser = Schemas["CurrentUser"];
export type LearningGoal = Schemas["LearningGoal"];
export type MyProfile = Schemas["MyProfile"];
export type LearnerSummary = Schemas["LearnerSummary"];
export type LearnerPage = Schemas["LearnerPage"];
export type LearnerProfile = Schemas["LearnerProfile"];
export type ConversationSummary = Schemas["ConversationSummary"];
export type ConversationState = Schemas["ConversationState"];
export type SendRestriction = Schemas["SendRestriction"];
export type Message = Schemas["Message"];
export type MessagePage = Schemas["MessagePage"];
export type UnreadCount = Schemas["UnreadCount"];
export type BlockedLearner = Schemas["BlockedLearner"];
export type UploadedImage = Schemas["UploadedImage"];
export type StudySummary = Schemas["StudySummary"];
export type WeeklyRanking = Schemas["WeeklyRanking"];
export type RankingEntry = Schemas["RankingEntry"];
// 並び順はスキーマに名前がないので、一覧の API のクエリから取り出す
export type SortOrder = NonNullable<
  NonNullable<paths["/topics/{slug}/posts"]["get"]["parameters"]["query"]>["sort"]
>;

export const api = {
  // --- 認証 ---

  signup: (email: string, password: string, displayName: string) =>
    request<CurrentUser>("/auth/signup", {
      method: "POST",
      body: JSON.stringify({ email, password, displayName }),
    }),

  login: (email: string, password: string) =>
    request<CurrentUser>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),

  logout: () => request<void>("/auth/logout", { method: "POST" }),

  // ログイン中の利用者を返す。未ログインは異常ではないので、401 は例外にせず null を返す
  me: async (): Promise<CurrentUser | null> => {
    try {
      return await request<CurrentUser>("/me");
    } catch (e) {
      if (e instanceof Error && "status" in e && e.status === 401) {
        return null;
      }
      throw e;
    }
  },

  updateDisplayName: (displayName: string) =>
    request<CurrentUser>("/me", {
      method: "PATCH",
      body: JSON.stringify({ displayName }),
    }),

  // --- 学習目標と自己紹介 ---

  goals: () => request<LearningGoal[]>("/goals"),

  myProfile: () => request<MyProfile>("/me/profile"),

  // goals には選んだ目標の slug をすべて渡す。渡さなかった目標は外れる
  updateMyProfile: (goals: string[], bio: string) =>
    request<MyProfile>("/me/profile", {
      method: "PUT",
      body: JSON.stringify({ goals, bio }),
    }),

  // --- ユーザー検索とプロフィール ---

  learners: (goal: string, page: number) =>
    request<LearnerPage>(`/learners?goal=${encodeURIComponent(goal)}&page=${page}`),

  learner: (learnerId: string) =>
    request<LearnerProfile>(`/learners/${encodeURIComponent(learnerId)}`),

  // --- 会話とメッセージ ---

  conversations: () => request<ConversationSummary[]>("/me/conversations"),

  unreadCount: () => request<UnreadCount>("/me/conversations/unread-count"),

  // 送れるかどうかと、送れない理由を返す
  conversation: (learnerId: string) =>
    request<ConversationState>(`/me/conversations/${encodeURIComponent(learnerId)}`),

  // 何も付けなければ最新の分、before はそれより前、after はそれより後を返す
  messages: (learnerId: string, cursor: { before: string } | { after: string } | null = null) =>
    request<MessagePage>(
      `/me/conversations/${encodeURIComponent(learnerId)}/messages${cursor ? `?${new URLSearchParams(cursor)}` : ""}`,
    ),

  sendMessage: (learnerId: string, body: string) =>
    request<Message>(`/me/conversations/${encodeURIComponent(learnerId)}/messages`, {
      method: "POST",
      body: JSON.stringify({ body }),
    }),

  markRead: (learnerId: string, messageId: string) =>
    request<void>(`/me/conversations/${encodeURIComponent(learnerId)}/read`, {
      method: "PUT",
      body: JSON.stringify({ messageId }),
    }),

  // --- ブロック ---

  blocks: () => request<BlockedLearner[]>("/me/blocks"),

  block: (learnerId: string) =>
    request<void>(`/me/blocks/${encodeURIComponent(learnerId)}`, { method: "PUT" }),

  unblock: (learnerId: string) =>
    request<void>(`/me/blocks/${encodeURIComponent(learnerId)}`, { method: "DELETE" }),

  // --- 掲示板 ---

  topics: () => request<Topic[]>("/topics"),

  posts: (slug: string, sort: SortOrder = "popular", page = 1) =>
    request<PostPage>(
      `/topics/${encodeURIComponent(slug)}/posts?sort=${sort}&page=${page}`,
    ),

  // すべてのトピックの投稿
  allPosts: (sort: SortOrder = "popular", page = 1) =>
    request<PostPage>(`/posts?sort=${sort}&page=${page}`),

  post: (postId: string) => request<Post>(`/posts/${encodeURIComponent(postId)}`),

  createPost: (slug: string, title: string, body: string) =>
    request<Post>(`/topics/${encodeURIComponent(slug)}/posts`, {
      method: "POST",
      body: JSON.stringify({ title, body }),
    }),

  updatePost: (postId: string, title: string, body: string) =>
    request<Post>(`/posts/${encodeURIComponent(postId)}`, {
      method: "PUT",
      body: JSON.stringify({ title, body }),
    }),

  deletePost: (postId: string) =>
    request<void>(`/posts/${encodeURIComponent(postId)}`, { method: "DELETE" }),

  like: (postId: string) =>
    request<void>(`/posts/${encodeURIComponent(postId)}/like`, { method: "PUT" }),

  unlike: (postId: string) =>
    request<void>(`/posts/${encodeURIComponent(postId)}/like`, { method: "DELETE" }),

  comments: (postId: string, page = 1) =>
    request<CommentPage>(`/posts/${encodeURIComponent(postId)}/comments?page=${page}`),

  createComment: (postId: string, body: string) =>
    request<Comment>(`/posts/${encodeURIComponent(postId)}/comments`, {
      method: "POST",
      body: JSON.stringify({ body }),
    }),

  updateComment: (commentId: string, body: string) =>
    request<Comment>(`/comments/${encodeURIComponent(commentId)}`, {
      method: "PUT",
      body: JSON.stringify({ body }),
    }),

  deleteComment: (commentId: string) =>
    request<void>(`/comments/${encodeURIComponent(commentId)}`, { method: "DELETE" }),

  // --- 学習記録 ---

  study: () => request<StudySummary>("/me/study"),

  // 今日の分がもう付いていても成功し、同じ値が返る
  recordStudy: () => request<StudySummary>("/me/study/today", { method: "PUT" }),

  ranking: () => request<WeeklyRanking>("/ranking"),

  // --- 画像 ---

  uploadImage: (file: File) =>
    request<UploadedImage>("/uploads", {
      method: "POST",
      headers: { "Content-Type": file.type },
      body: file,
      signal: AbortSignal.timeout(60_000),
    }),
};
