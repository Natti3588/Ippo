import { useState } from "react";
import { AlertDialog } from "@astryxdesign/core/AlertDialog";
import type { CommentPage } from "@/lib/api";
import { formatDateTime } from "@/lib/format";
import { ApiError } from "@/lib/problem";
import { CommentForm } from "./CommentForm";

type Props = {
  data: CommentPage;
  loginHref: string;
  disabled: boolean;
  onUpdate: (id: string, body: string) => Promise<void>;
  onDelete: (id: string) => Promise<void>;
};

export function CommentList({ data, loginHref, disabled, onUpdate, onDelete }: Props) {
  const [editing, setEditing] = useState<string | null>(null);
  const [confirming, setConfirming] = useState<string | null>(null);
  const [failure, setFailure] = useState<string | null>(null);

  async function remove() {
    if (!confirming || disabled) return;
    setFailure(null);
    try {
      await onDelete(confirming);
    } catch (err) {
      setFailure(err instanceof ApiError ? err.detail : "削除に失敗しました");
    } finally {
      setConfirming(null);
    }
  }

  if (data.items.length === 0) {
    return (
      <p className="text-secondary">
        {data.totalCount === 0 ? "まだコメントはありません" : "このページにコメントはありません"}
      </p>
    );
  }

  return (
    <>
      {failure && <p role="alert" className="text-error">{failure}</p>}
      <ol className="divide-y divide-border border-t border-border">
        {data.items.map((comment) => (
          <li key={comment.id} id={`comment-${comment.id}`} className="flex scroll-mt-6 flex-col gap-2 py-4 last:pb-0">
            <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1 text-sm text-secondary">
              <span className="font-bold text-primary wrap-anywhere">{comment.authorName}</span>
              {comment.isMine && <span className="font-bold text-accent">あなた</span>}
              <time dateTime={comment.createdAt}>{formatDateTime(comment.createdAt)}</time>
              {comment.updatedAt && <span>編集済み</span>}
            </div>
            {comment.isMine && editing === comment.id ? (
              <CommentForm
                initialBody={comment.body}
                loginHref={loginHref}
                disabled={disabled}
                onSave={async (body) => {
                  await onUpdate(comment.id, body);
                  setEditing(null);
                }}
                onCancel={() => setEditing(null)}
              />
            ) : (
              <>
                <p className="leading-relaxed whitespace-pre-wrap wrap-anywhere">{comment.body}</p>
                {comment.isMine && (
                  <div className="flex gap-4 text-sm underline-offset-4">
                    <button
                      type="button"
                      disabled={disabled || editing !== null}
                      className="min-h-9 text-secondary underline hover:text-primary disabled:opacity-50"
                      onClick={() => setEditing(comment.id)}
                    >
                      編集する
                    </button>
                    <button
                      type="button"
                      disabled={disabled || editing !== null}
                      className="min-h-9 text-error underline disabled:opacity-50"
                      onClick={() => setConfirming(comment.id)}
                    >
                      削除する
                    </button>
                  </div>
                )}
              </>
            )}
          </li>
        ))}
      </ol>
      <AlertDialog
        isOpen={confirming !== null}
        onOpenChange={(open) => !open && !disabled && setConfirming(null)}
        title="このコメントを削除しますか？"
        description="削除すると元に戻せません"
        actionLabel="削除する"
        actionVariant="destructive"
        isActionLoading={disabled}
        onAction={remove}
      />
    </>
  );
}
