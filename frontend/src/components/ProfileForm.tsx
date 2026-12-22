"use client";

import { useState } from "react";
import { useForm } from "react-hook-form";
import useSWR from "swr";
import { Counter } from "@/components/Counter";
import { api, type LearningGoal, type MyProfile } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { ApiError } from "@/lib/problem";

const MAX_BIO = 500;

type FormValues = {
  goals: string[];
  bio: string;
};

function toFormValues(profile: MyProfile): FormValues {
  return { goals: profile.goals.map((goal) => goal.slug), bio: profile.bio };
}

export function ProfileForm() {
  const { user } = useAuth();
  const { data: goals, error: goalsError } = useSWR("goals", () => api.goals());
  // キーに利用者を含める。人が変わったとき、前の人の自己紹介が残らない
  const { data: profile, error: profileError, mutate } = useSWR(
    user ? ["my-profile", user.email] : null,
    () => api.myProfile(),
  );

  return (
    <section className="border-t border-border py-6">
      <h2 className="mb-4 text-xl font-bold text-primary">学習目標と自己紹介</h2>
      {user && goals && profile ? (
        <Fields
          key={user.email}
          goals={goals}
          profile={profile}
          onSaved={(next) => mutate(next, { revalidate: false })}
        />
      ) : goalsError || profileError ? (
        <p role="alert" className="text-sm text-error">学習目標と自己紹介を読み込めませんでした</p>
      ) : null}
    </section>
  );
}

// 初期値は読み込めてから決まるので、フォームを中の部品に分ける
function Fields({
  goals,
  profile,
  onSaved,
}: {
  goals: LearningGoal[];
  profile: MyProfile;
  onSaved: (next: MyProfile) => Promise<unknown>;
}) {
  const [failure, setFailure] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);

  const {
    register,
    control,
    handleSubmit,
    reset,
    formState: { errors, isDirty, isSubmitting },
  } = useForm<FormValues>({
    mode: "onBlur",
    defaultValues: toFormValues(profile),
  });

  async function onSubmit(values: FormValues) {
    setFailure(null);
    setSaved(false);
    try {
      const updated = await api.updateMyProfile(values.goals, values.bio);
      await onSaved(updated);
      reset(toFormValues(updated));
      setSaved(true);
    } catch (err) {
      setFailure(err instanceof ApiError ? err.detail : "通信に失敗しました");
    }
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate className="flex flex-col gap-6">
      <fieldset aria-describedby="goals-help">
        <legend className="mb-2 text-sm font-bold text-primary">学習目標</legend>
        <p id="goals-help" className="mb-2 text-sm text-secondary">
          いくつでも選べ、選ばなくても保存できます。1つ以上選ぶと、ほかの学習者がユーザー検索をしたときに表示されます。
        </p>
        <div className="flex flex-wrap gap-x-6">
          {goals.map((goal) => (
            <label
              key={goal.slug}
              className="inline-flex min-h-11 cursor-pointer items-center gap-2 text-base text-primary"
            >
              <input
                type="checkbox"
                value={goal.slug}
                {...register("goals")}
                className="size-5 accent-accent"
              />
              {goal.name}
            </label>
          ))}
        </div>
      </fieldset>

      <div className="flex flex-col gap-2">
        <div className="flex items-baseline justify-between gap-4">
          <label htmlFor="bio" className="text-sm font-bold text-primary">
            自己紹介
          </label>
          <Counter control={control} name="bio" max={MAX_BIO} />
        </div>
        <p id="bio-help" className="text-sm text-secondary">
          プロフィールに表示され、ログインした学習者が見られます。書かなくても保存できます。
        </p>
        <textarea
          id="bio"
          rows={6}
          aria-invalid={errors.bio ? true : undefined}
          aria-describedby={errors.bio ? "bio-help bio-error" : "bio-help"}
          {...register("bio", {
            // 絵文字で Counter とずれないよう、maxLength を使わず [...str] で数える
            validate: (value) =>
              [...value].length <= MAX_BIO || "自己紹介は500文字以内にしてください",
          })}
          className={`w-full resize-y rounded-md border bg-surface p-3 text-base text-primary ${
            errors.bio ? "border-2 border-error" : "border-strong"
          }`}
        />
        {errors.bio && (
          <p id="bio-error" className="text-sm text-error">
            {errors.bio.message}
          </p>
        )}
      </div>

      {failure && (
        <div role="alert" className="border-l-4 border-error bg-surface p-3.5">
          <p className="text-sm text-error">{failure}</p>
        </div>
      )}

      {/* 保存したあとに書き換えたら消す */}
      {saved && !isDirty && (
        <div role="status" className="border-l-4 border-accent bg-surface p-3.5">
          <p className="text-sm text-accent">学習目標と自己紹介を保存しました</p>
        </div>
      )}

      <div>
        <button
          type="submit"
          disabled={isSubmitting}
          className="inline-flex min-h-12 items-center rounded-md bg-accent px-6 py-3 text-base font-bold text-on-accent disabled:opacity-60 enabled:hover:opacity-90 transition-colors"
        >
          {isSubmitting ? "保存中…" : "保存する"}
        </button>
      </div>
    </form>
  );
}
