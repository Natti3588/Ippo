"use client";

import Link from "next/link";
import { useState } from "react";
import useSWR from "swr";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { ApiError } from "@/lib/problem";
import { showToast } from "@/lib/toast";

export function BlockedLearners() {
  const { user, setUser } = useAuth();
  const { data: learners, error, mutate } = useSWR(
    user ? ["blocks", user.id] : null,
    () => api.blocks(),
  );
  const [removing, setRemoving] = useState<string | null>(null);
  const [failure, setFailure] = useState<string | null>(null);

  async function unblock(learnerId: string) {
    setFailure(null);
    setRemoving(learnerId);
    try {
      await api.unblock(learnerId);
      await mutate();
      showToast("ブロックを解除しました");
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) void setUser(null);
      setFailure(err instanceof ApiError ? err.detail : "通信に失敗しました");
    } finally {
      setRemoving(null);
    }
  }

  return (
    <section id="blocked-learners" className="scroll-mt-6 border-t border-border py-6">
      <h2 className="mb-4 text-xl font-bold text-primary">ブロックした学習者</h2>
      {failure && <p role="alert" className="mb-3 text-sm text-error">{failure}</p>}
      {learners ? (
        learners.length === 0 ? (
          <p className="text-secondary">ブロックした学習者はいません。</p>
        ) : (
          <ul className="divide-y divide-border">
            {learners.map((learner) => (
              <li key={learner.id} className="flex items-center justify-between gap-4 py-3 first:pt-0 last:pb-0">
                <Link
                  id={`blocked-${learner.id}`}
                  href={`/learners/${learner.id}`}
                  className="min-w-0 text-primary underline underline-offset-4 wrap-anywhere"
                >
                  {learner.displayName}
                </Link>
                <button
                  type="button"
                  aria-describedby={`blocked-${learner.id}`}
                  disabled={removing !== null}
                  onClick={() => unblock(learner.id)}
                  className="inline-flex min-h-11 shrink-0 items-center rounded-md border border-strong bg-surface px-5 py-2.5 text-sm text-primary enabled:hover:bg-muted enabled:hover:border-accent transition-colors disabled:opacity-60"
                >
                  解除
                </button>
              </li>
            ))}
          </ul>
        )
      ) : error ? (
        <p role="alert" className="text-sm text-error">ブロックした学習者の一覧を読み込めませんでした</p>
      ) : null}
    </section>
  );
}
