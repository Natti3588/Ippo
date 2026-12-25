"use client";

import Link from "next/link";
import { useEffect, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { Counter } from "@/components/Counter";
import { useAuth } from "@/lib/auth";
import { formatDateTime } from "@/lib/format";
import { restrictionText, useMessageThread } from "@/lib/messages";
import { ApiError } from "@/lib/problem";

const MAX_BODY = 500;
const BODY_ERROR = "メッセージは前後の空白を除き1文字以上500文字以内にしてください";

type FormValues = {
  body: string;
};

const messageElement = (id: string) => document.getElementById(`message-${id}`);

export function MessageThread({ learnerId }: { learnerId: string }) {
  const { user } = useAuth();
  const { state, thread, error, loadOlder, send } = useMessageThread(learnerId);
  const [loadingOlder, setLoadingOlder] = useState(false);
  const [olderFailed, setOlderFailed] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  const {
    register,
    control,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({ defaultValues: { body: "" } });

  const end = useRef<HTMLDivElement>(null);
  const previousLast = useRef<string | undefined>(undefined);
  const ready = state !== undefined && thread !== undefined;
  const lastId = thread?.items.at(-1)?.id;

  // 開いたときは最後まで送る。そのあとは、最後のメッセージが見えていたときだけ新しい分へ送る
  useEffect(() => {
    if (!ready) return;
    const previous = previousLast.current && messageElement(previousLast.current);
    previousLast.current = lastId;
    if (!previous || previous.getBoundingClientRect().top < window.innerHeight) {
      end.current?.scrollIntoView({ block: "nearest" });
    }
  }, [ready, lastId]);

  async function onLoadOlder() {
    const first = thread?.items[0];
    if (!first) return;
    const top = messageElement(first.id)?.getBoundingClientRect().top ?? 0;
    setLoadingOlder(true);
    setOlderFailed(false);
    try {
      await loadOlder();
      // 上に足した分だけ送り、読んでいた場所を動かさない
      requestAnimationFrame(() => {
        window.scrollBy(0, (messageElement(first.id)?.getBoundingClientRect().top ?? top) - top);
      });
    } catch {
      setOlderFailed(true);
    } finally {
      setLoadingOlder(false);
    }
  }

  async function onSubmit(values: FormValues) {
    setFailure(null);
    try {
      await send(values.body);
      reset();
    } catch (err) {
      setFailure(err instanceof ApiError ? err.detail : "通信に失敗しました");
    }
  }

  if (!ready) {
    if (!error) return null;
    // 形の正しくない ID は 400 で返るが、利用者には「見つからない」と同じ
    const message = !(error instanceof ApiError)
      ? "読み込みに失敗しました"
      : error.status === 400 && learnerId !== user?.id
        ? "ユーザーが見つかりません"
        : error.detail;
    return <p role="alert" className="text-error">{message}</p>;
  }

  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-2xl font-bold text-primary wrap-anywhere">
        <Link href={`/learners/${state.partner.id}`} className="underline underline-offset-4">
          {state.partner.displayName}
        </Link>{" "}
        さんとの会話
      </h1>

      {thread.hasMore && (
        <div className="flex flex-col items-center gap-2">
          <button
            type="button"
            disabled={loadingOlder}
            onClick={onLoadOlder}
            className="min-h-11 text-primary underline underline-offset-4 disabled:opacity-60"
          >
            前のメッセージを読む
          </button>
          {olderFailed && <p role="alert" className="text-sm text-error">読み込みに失敗しました</p>}
        </div>
      )}

      {thread.items.length === 0 ? (
        <p className="text-secondary">メッセージはまだありません。</p>
      ) : (
        <ol className="flex flex-col gap-5">
          {thread.items.map((message) => (
            <li
              key={message.id}
              id={`message-${message.id}`}
              className={`flex flex-col gap-1 ${message.isMine ? "items-end" : "items-start"}`}
            >
              <div className="flex max-w-full flex-wrap items-baseline gap-x-3 text-sm text-secondary">
                <span className="font-bold text-primary wrap-anywhere">
                  {message.isMine ? user?.displayName : state.partner.displayName}
                </span>
                <time dateTime={message.sentAt}>{formatDateTime(message.sentAt)}</time>
              </div>
              <p
                className={`max-w-[85%] rounded-lg border border-border px-4 py-2.5 leading-relaxed whitespace-pre-wrap wrap-anywhere ${
                  message.isMine ? "bg-accent-muted" : "bg-surface"
                }`}
              >
                {message.body}
              </p>
            </li>
          ))}
        </ol>
      )}

      {state.canSend ? (
        <form onSubmit={handleSubmit(onSubmit)} noValidate className="flex flex-col gap-2 border-t border-border pt-5">
          <div className="flex items-baseline justify-between gap-4">
            <label htmlFor="message-body" className="text-sm font-bold text-primary">
              メッセージ
            </label>
            <Counter control={control} name="body" max={MAX_BODY} />
          </div>
          <textarea
            id="message-body"
            rows={3}
            readOnly={isSubmitting}
            aria-invalid={errors.body ? true : undefined}
            aria-describedby={errors.body ? "message-body-error" : undefined}
            {...register("body", {
              validate: (value) => {
                const count = [...value.trim()].length;
                return (count >= 1 && count <= MAX_BODY) || BODY_ERROR;
              },
            })}
            className={`w-full resize-y rounded-md border bg-surface p-3 text-base text-primary ${
              errors.body ? "border-2 border-error" : "border-strong"
            }`}
          />
          {errors.body && (
            <p id="message-body-error" role="alert" className="text-sm text-error">
              {errors.body.message}
            </p>
          )}
          {failure && <p role="alert" className="text-sm text-error">{failure}</p>}
          <div>
            <button
              type="submit"
              disabled={isSubmitting}
              className="inline-flex min-h-11 items-center rounded-md bg-accent px-5 py-2.5 text-base font-bold text-on-accent disabled:opacity-60 enabled:hover:opacity-90 transition-colors"
            >
              {isSubmitting ? "送信中…" : "送信する"}
            </button>
          </div>
        </form>
      ) : (
        state.restriction && (
          <p role="status" className="border-t border-border pt-5 text-secondary">
            {restrictionText(state.restriction)}
          </p>
        )
      )}
      <div ref={end} />
    </div>
  );
}
