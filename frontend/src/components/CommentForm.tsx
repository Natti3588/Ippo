import Link from "next/link";
import { useId, useState, type FormEvent } from "react";
import { ApiError } from "@/lib/problem";

type Props = {
  initialBody?: string;
  loginHref: string;
  disabled: boolean;
  onSave: (body: string) => Promise<void>;
  onCancel?: () => void;
};

export function CommentForm({ initialBody, loginHref, disabled, onSave, onCancel }: Props) {
  const id = useId();
  const [body, setBody] = useState(initialBody ?? "");
  const [failure, setFailure] = useState<string | null>(null);
  const [expired, setExpired] = useState(false);
  // 文字数は Go 側と一致させるため、前後の空白を除いて Unicode コードポイント単位で数える。
  const trimmed = body.trim();
  const count = [...trimmed].length;
  const invalid = count > 500 || (body.length > 0 && count === 0);
  const editing = initialBody !== undefined;

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (disabled || !count || invalid) return;

    setFailure(null);
    setExpired(false);
    try {
      await onSave(trimmed);
      if (!editing) setBody("");
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) {
        setExpired(true);
      } else {
        setFailure(err instanceof ApiError ? err.detail : "コメントの送信・変更に失敗しました");
      }
    }
  }

  return (
    <form className="flex flex-col gap-2" onSubmit={submit}>
      <textarea
        aria-label={editing ? "コメントを編集する" : "コメントを書く"}
        aria-describedby={id}
        aria-invalid={invalid}
        rows={3}
        placeholder="質問や感想を気軽に書いてみてください"
        value={body}
        onChange={(event) => setBody(event.target.value)}
        readOnly={disabled}
        className="w-full resize-y rounded-md border border-strong bg-surface p-3.5 text-base text-primary aria-invalid:border-error"
      />
      <div className="flex items-center justify-between gap-2">
        <span id={id} className={`text-sm tabular-nums ${invalid ? "text-error" : "text-secondary"}`}>
          {count} / 500
        </span>
        <div className="flex flex-wrap items-center justify-end gap-4">
          {onCancel && (
            <button type="button" disabled={disabled} onClick={onCancel} className="text-sm text-secondary underline underline-offset-4">
              やめる
            </button>
          )}
          <button
            type="submit"
            disabled={disabled || count === 0 || invalid}
            className="min-h-11 rounded-md bg-accent px-4 py-2 text-sm font-bold text-on-accent enabled:hover:opacity-90 disabled:opacity-60"
          >
            {editing ? "変更を保存する" : "コメントを投稿する"}
          </button>
        </div>
      </div>
      {invalid && <p role="alert" className="text-sm text-error">コメントは前後の空白を除いて1〜500文字で入力してください</p>}
      {failure && <p role="alert" className="text-error">{failure}</p>}
      {expired && (
        <p role="alert" className="text-error">
          ログインの有効期限が切れたため、再度ログインしてください。{" "}
          <Link href={loginHref} className="underline underline-offset-4">ログイン</Link>
        </p>
      )}
    </form>
  );
}
