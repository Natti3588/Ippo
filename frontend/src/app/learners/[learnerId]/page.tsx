"use client";

import { useParams } from "next/navigation";
import useSWR from "swr";
import { Button } from "@astryxdesign/core/Button";
import { Card } from "@astryxdesign/core/Card";
import { GoalTags } from "@/components/GoalTags";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { withNext } from "@/lib/next-path";
import { ApiError } from "@/lib/problem";

export default function LearnerProfilePage() {
  const { learnerId } = useParams<{ learnerId: string }>();
  const { user } = useAuth();
  const { data: learner, error } = useSWR(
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
        ? "学習者が見つかりません"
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
