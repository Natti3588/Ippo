"use client";

import { useParams } from "next/navigation";
import { useState } from "react";
import useSWR from "swr";
import { AlertDialog } from "@astryxdesign/core/AlertDialog";
import { Badge } from "@astryxdesign/core/Badge";
import { Button } from "@astryxdesign/core/Button";
import { Card } from "@astryxdesign/core/Card";
import { GoalTags } from "@/components/GoalTags";
import { api, type LearnerProfile } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { withNext } from "@/lib/next-path";
import { ApiError } from "@/lib/problem";
import { showToast } from "@/lib/toast";

export default function LearnerProfilePage() {
  const { learnerId } = useParams<{ learnerId: string }>();
  const { user } = useAuth();
  const { data: learner, error, mutate } = useSWR(
    user ? ["learner", user.id, learnerId] : null,
    () => api.learner(learnerId),
  );

  if (user === null) {
    return (
      <main className="mx-auto w-full max-w-3xl px-4 py-10 md:px-5">
        <p className="mb-5 text-base text-primary">プロフィールを見るにはログインが必要です。</p>
        <Button label="ログイン" href={withNext("/login", `/learners/${learnerId}`)} variant="primary" />
      </main>
    );
  }

  if (error) {
    // 形の正しくない ID は 400 で返るが、利用者には「見つからない」と同じ
    const message = !(error instanceof ApiError)
      ? "読み込みに失敗しました"
      : error.status === 400
        ? "ユーザーが見つかりません"
        : error.detail;
    return (
      <main className="mx-auto w-full max-w-3xl px-4 py-10 md:px-5">
        <p role="alert" className="text-error">
          {message}
        </p>
      </main>
    );
  }

  if (!learner) return null;

  return (
    <main className="mx-auto w-full max-w-3xl px-4 py-10 md:px-5">
      <Card padding={6}>
        <div className="flex flex-col gap-5">
          <div className="flex flex-col gap-3">
            <h1 className="text-2xl font-bold text-primary wrap-anywhere">{learner.displayName}</h1>
            {learner.goals.length > 0 ? (
              <GoalTags goals={learner.goals} />
            ) : (
              <p className="text-secondary">学習目標は選ばれていません。</p>
            )}
          </div>

          {!learner.isMe && <Actions learner={learner} onChanged={() => mutate()} />}

          <dl className="flex flex-wrap gap-x-10 gap-y-3 border-y border-border py-5">
            <div>
              <dt className="text-sm text-secondary">連続学習日数</dt>
              <dd className="text-xl font-bold tabular-nums">{`${learner.currentStreak} 日`}</dd>
            </div>
            <div>
              <dt className="text-sm text-secondary">累計学習日数</dt>
              <dd className="text-xl font-bold tabular-nums">{`${learner.totalDays} 日`}</dd>
            </div>
          </dl>

          <section className="flex flex-col gap-2">
            <h2 className="text-lg font-bold text-primary">自己紹介</h2>
            {learner.bio ? (
              <p className="max-w-[40em] leading-relaxed whitespace-pre-wrap wrap-anywhere">{learner.bio}</p>
            ) : (
              <p className="text-secondary">自己紹介は書かれていません。</p>
            )}
          </section>
        </div>
      </Card>
    </main>
  );
}

function Actions({ learner, onChanged }: { learner: LearnerProfile; onChanged: () => Promise<unknown> }) {
  const { setUser } = useAuth();
  const [confirming, setConfirming] = useState(false);
  const [saving, setSaving] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);

  async function save(request: () => Promise<void>, done: string) {
    setFailure(null);
    setSaving(true);
    try {
      await request();
      await onChanged();
      showToast(done);
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) void setUser(null);
      setFailure(err instanceof ApiError ? err.detail : "通信に失敗しました");
    } finally {
      setSaving(false);
      setConfirming(false);
    }
  }

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-3">
        <Button label="メッセージを送る" href={`/messages/${learner.id}`} variant="primary" />
        {learner.blocking ? (
          <>
            <Badge label="ブロック中" variant="neutral" />
            <Button
              label="ブロックを解除"
              variant="secondary"
              isLoading={saving}
              onClick={() => save(() => api.unblock(learner.id), "ブロックを解除しました")}
            />
          </>
        ) : (
          <Button label="ブロック" variant="secondary" onClick={() => setConfirming(true)} />
        )}
      </div>
      {failure && <p role="alert" className="text-sm text-error">{failure}</p>}
      <AlertDialog
        isOpen={confirming}
        onOpenChange={(open) => !open && !saving && setConfirming(false)}
        title={`${learner.displayName} さんをブロックしますか？`}
        description="お互いにメッセージを送れなくなります。解除は相手のプロフィールからできます。"
        actionLabel="ブロックする"
        actionVariant="destructive"
        isActionLoading={saving}
        onAction={() => save(() => api.block(learner.id), "ブロックしました")}
      />
    </div>
  );
}
