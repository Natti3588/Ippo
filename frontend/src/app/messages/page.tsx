"use client";

import Link from "next/link";
import { Button } from "@astryxdesign/core/Button";
import { Card } from "@astryxdesign/core/Card";
import { ConversationItem } from "@/components/ConversationItem";
import { useAuth } from "@/lib/auth";
import { useConversations } from "@/lib/messages";
import { withNext } from "@/lib/next-path";
import { ApiError } from "@/lib/problem";

export default function ConversationsPage() {
  const { user } = useAuth();
  const { data: conversations, error } = useConversations();

  if (user === null) {
    return (
      <main className="mx-auto w-full max-w-3xl px-4 py-10 md:px-5">
        <p className="mb-5 text-base text-primary">メッセージを使うにはログインが必要です。</p>
        <Button label="ログイン" href={withNext("/login", "/messages")} variant="primary" />
      </main>
    );
  }

  if (!user) return null;

  return (
    <main className="mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-10 md:px-5">
      <h1 className="text-2xl font-bold text-primary">メッセージ</h1>

      {error && !conversations && (
        <p role="alert" className="text-error">
          {error instanceof ApiError ? error.detail : "読み込みに失敗しました"}
        </p>
      )}

      {conversations && (
        <Card padding={5}>
          {conversations.length === 0 ? (
            <div className="flex flex-col gap-3">
              <p className="text-secondary">
                ほかのユーザーのプロフィールからメッセージを送ると、ここに会話が表示されます。
              </p>
              <Link href="/learners" className="self-start text-primary underline underline-offset-4">
                ユーザー検索
              </Link>
            </div>
          ) : (
            <ul>
              {conversations.map((conversation) => (
                <ConversationItem key={conversation.partner.id} conversation={conversation} />
              ))}
            </ul>
          )}
        </Card>
      )}
    </main>
  );
}
