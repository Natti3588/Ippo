"use client";

import Link from "next/link";
import useSWR from "swr";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth";

export function BlockedLearners() {
  const { user } = useAuth();
  const { data: learners, error } = useSWR(
    user ? ["blocks", user.id] : null,
    () => api.blocks(),
  );

  return (
    <section className="border-t border-border py-6">
      <h2 className="mb-4 text-xl font-bold text-primary">ブロックしたユーザー</h2>
      {learners ? (
        learners.length === 0 ? (
          <p className="text-secondary">ブロックしたユーザーはいません。</p>
        ) : (
          <>
            <p className="mb-3 text-sm text-secondary">名前を押すとプロフィールが開き、ブロックを解除できます。</p>
            <ul className="divide-y divide-border">
              {learners.map((learner) => (
                <li key={learner.id} className="py-3 first:pt-0 last:pb-0">
                  <Link
                    href={`/learners/${learner.id}`}
                    className="text-primary underline underline-offset-4 wrap-anywhere"
                  >
                    {learner.displayName}
                  </Link>
                </li>
              ))}
            </ul>
          </>
        )
      ) : error ? (
        <p role="alert" className="text-sm text-error">ブロックしたユーザーの一覧を読み込めませんでした</p>
      ) : null}
    </section>
  );
}
