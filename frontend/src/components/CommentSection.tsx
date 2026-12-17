"use client";

import { useSearchParams } from "next/navigation";
import { useEffect, useRef } from "react";
import { Button } from "@astryxdesign/core/Button";
import { Card } from "@astryxdesign/core/Card";
import { Pagination } from "@astryxdesign/core/Pagination";
import type { Post } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { withNext } from "@/lib/next-path";
import { ApiError } from "@/lib/problem";
import { useComments } from "@/lib/use-comments";
import { CommentForm } from "./CommentForm";
import { CommentList } from "./CommentList";

export function CommentSection({ post }: { post: Post }) {
  const { user } = useAuth();
  const section = useRef<HTMLElement>(null);
  const scrolled = useRef(false);
  const query = useSearchParams().toString();
  const loginHref = withNext("/login", `/posts/${post.id}${query ? "?" + query : ""}#comments`);
  const { data, error, page, setPage, busy, create, update, remove, refreshFailed, retry } =
    useComments(post.id, user && user.email);
  const disabled = busy || refreshFailed;

  // 遷移直後はコメント欄が未描画のことがあるため、一覧表示後にアンカーへスクロールする。
  useEffect(() => {
    if (!scrolled.current && (data || error) && window.location.hash === "#comments") {
      section.current?.scrollIntoView();
      scrolled.current = true;
    }
  }, [data, error]);

  return (
    <section id="comments" ref={section} aria-labelledby="comments-heading" className="scroll-mt-6">
      <Card padding={5}>
        <div className="flex flex-col gap-5">
          <h2 id="comments-heading" className="flex items-center gap-2 text-lg font-bold">
            コメント
            <span className="text-sm font-normal text-secondary tabular-nums">
              {data?.totalCount ?? post.commentCount}件
            </span>
          </h2>
          {user ? (
            <CommentForm key={user.email} disabled={disabled} loginHref={loginHref} onSave={create} />
          ) : user === null && (
            <div>
              <Button label="ログインしてコメントする" href={loginHref} variant="primary" />
            </div>
          )}
          {refreshFailed || error ? (
            <div role="alert" className="flex flex-wrap items-center gap-3 text-error">
              {refreshFailed
                ? "コメントの操作は完了しましたが一覧の更新に失敗したため、再読み込みしてください"
                : error instanceof ApiError ? error.detail : "読み込みに失敗しました"}
              <button type="button" disabled={busy} className="text-primary underline underline-offset-4" onClick={retry}>
                再読み込みする
              </button>
            </div>
          ) : !data && (
            <p role="status" className="text-secondary">コメントを読み込んでいます</p>
          )}
          {data && (
            <>
              <CommentList
                key={page}
                data={data}
                loginHref={loginHref}
                disabled={disabled}
                onUpdate={update}
                onDelete={remove}
              />
              {(data.totalPages > 1 || page > 1) && (
                <div className="flex justify-center">
                  <Pagination
                    page={page}
                    isDisabled={disabled}
                    totalPages={data.totalPages}
                    onChange={(next) => {
                      setPage(next);
                      section.current?.scrollIntoView();
                    }}
                  />
                </div>
              )}
            </>
          )}
        </div>
      </Card>
    </section>
  );
}
