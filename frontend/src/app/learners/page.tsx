"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { Suspense } from "react";
import useSWR from "swr";
import { Button } from "@astryxdesign/core/Button";
import { Card } from "@astryxdesign/core/Card";
import { Selector } from "@astryxdesign/core/Selector";
import { LearnerItem } from "@/components/LearnerItem";
import { Pagination } from "@/components/Pagination";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { withNext } from "@/lib/next-path";
import { ApiError } from "@/lib/problem";

export default function LearnersPage() {
  // useSearchParams を使うので Suspense で包む
  return (
    <Suspense>
      <LearnerSearch />
    </Suspense>
  );
}

function LearnerSearch() {
  const router = useRouter();
  const params = useSearchParams();
  const { user } = useAuth();

  const goal = params.get("goal") || undefined;

  const { data: goals, error: goalsError } = useSWR("goals", () => api.goals());
  // 設定の画面と同じキーにする。目標を選び直すと、ここにもすぐ反映される
  const { data: profile } = useSWR(user ? ["my-profile", user.email] : null, () => api.myProfile());

  const parsed = Number.parseInt(params.get("page") ?? "", 10);
  const page = Number.isInteger(parsed) && parsed >= 1 ? parsed : 1;

  if (user === null) {
    const query = params.toString();
    return (
      <main className="mx-auto w-full max-w-3xl px-4 py-10 md:px-5">
        <p className="mb-5 text-base text-primary">ユーザー検索を使うにはログインが必要です。</p>
        <Button
          label="ログイン"
          href={withNext("/login", query ? `/learners?${query}` : "/learners")}
          variant="primary"
        />
      </main>
    );
  }

  // 確かめている最中は何も出さない
  if (!user) return null;

  return (
    <main className="mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-10 md:px-5">
      <h1 className="text-2xl font-bold text-primary">ユーザー検索</h1>

      {goals && (
        <Selector
          label="学習目標"
          options={goals.map(({ slug, name }) => ({ value: slug, label: name }))}
          value={goal}
          placeholder="学習目標を選択"
          // 目標は URL に出す。戻るボタンで前の目標に戻れる
          onChange={(slug) => router.push(`/learners?goal=${slug}`)}
          presentation="adaptive"
          width={240}
        />
      )}

      {profile?.goals.length === 0 && (
        <p className="text-sm text-secondary">
          学習目標を選ぶと、ほかの人のユーザー検索に自分が表示されます。
          <Link href="/settings" className="inline-block text-primary underline underline-offset-4">
            設定で学習目標を選ぶ
          </Link>
        </p>
      )}

      {goalsError && <ErrorMessage error={goalsError} />}

      {goals &&
        (goal ? (
          // 前の目標の一覧やエラーを残さないよう、目標ごとに key を付けて作り直す
          <LearnerResults key={goal} userId={user.id} goal={goal} page={page} />
        ) : (
          <p className="text-secondary">学習目標を選ぶと、その目標のユーザーが表示されます。</p>
        ))}
    </main>
  );
}

function LearnerResults({ userId, goal, page }: { userId: string; goal: string; page: number }) {
  // 自分は結果に出ないので、キーに利用者を含める
  const { data, error } = useSWR(
    ["learners", userId, goal, page],
    () => api.learners(goal, page),
    { keepPreviousData: true },
  );

  return (
    <>
      {error && <ErrorMessage error={error} />}

      {data && (
        <Card padding={5}>
          {data.items.length === 0 ? (
            <p className="text-secondary">
              {page > 1 ? "このページにはユーザーがいません。" : "この学習目標には、ほかのユーザーがまだいません。"}
            </p>
          ) : (
            <ul>
              {data.items.map((learner) => (
                <LearnerItem key={learner.id} learner={learner} />
              ))}
            </ul>
          )}
        </Card>
      )}

      {data && (
        <Pagination
          page={page}
          totalPages={data.totalPages}
          getPageHref={(p) => `/learners?goal=${goal}&page=${p}`}
        />
      )}
    </>
  );
}

function ErrorMessage({ error }: { error: unknown }) {
  return (
    <p role="alert" className="text-error">
      {error instanceof ApiError ? error.detail : "読み込みに失敗しました"}
    </p>
  );
}
