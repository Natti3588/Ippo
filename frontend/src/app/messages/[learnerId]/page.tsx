"use client";

import { useParams } from "next/navigation";
import { Button } from "@astryxdesign/core/Button";
import { MessageThread } from "@/components/MessageThread";
import { useAuth } from "@/lib/auth";
import { withNext } from "@/lib/next-path";

export default function ConversationPage() {
  const { learnerId } = useParams<{ learnerId: string }>();
  const { user } = useAuth();

  if (user === null) {
    return (
      <main className="mx-auto w-full max-w-3xl px-4 py-10 md:px-5">
        <p className="mb-5 text-base text-primary">メッセージを使うにはログインが必要です。</p>
        <Button label="ログイン" href={withNext("/login", `/messages/${learnerId}`)} variant="primary" />
      </main>
    );
  }

  if (!user) return null;

  return (
    <main className="mx-auto w-full max-w-3xl px-4 py-10 md:px-5">
      <MessageThread key={`${user.id}/${learnerId}`} learnerId={learnerId} />
    </main>
  );
}
