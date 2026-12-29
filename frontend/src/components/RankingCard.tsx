"use client";

import Link from "next/link";
import useSWR from "swr";
import { Card } from "@astryxdesign/core/Card";
import { Heading } from "@astryxdesign/core/Heading";
import { Skeleton } from "@astryxdesign/core/Skeleton";
import { Text } from "@astryxdesign/core/Text";
import { api, type RankingEntry } from "@/lib/api";
import { useAuth } from "@/lib/auth";

const TOP_COUNT = 5;
// API が返す上位の人数。自分がこの中にいなければ、最後に自分の行が付く
const RANKING_LIMIT = 100;

export function isRankingKey(key: unknown): boolean {
  return Array.isArray(key) && key[0] === "ranking";
}

// new Date("2026-11-23") は UTC の 0:00 になり、日本より西では前の日になるので、文字列のまま分ける
function weekLabel(weekStart: string, weekEnd: string): string {
  const monthDay = (date: string) => {
    const [, month, day] = date.split("-");
    return `${Number(month)}/${Number(day)}`;
  };
  return `${monthDay(weekStart)}〜${monthDay(weekEnd)}`;
}

function RankingRow({ entry, full }: { entry: RankingEntry; full: boolean }) {
  return (
    <li className={`flex items-baseline gap-3 tabular-nums ${entry.isMe ? "font-bold" : ""}`}>
      <span className="w-12 shrink-0 text-right">{`${entry.rank} 位`}</span>
      <span className="min-w-0 flex-1 wrap-anywhere">{entry.displayName}</span>
      <span className="shrink-0">{`${entry.weeklyDays} 日`}</span>
      {full && <span className="shrink-0 text-secondary">{`累計 ${entry.totalDays} 日`}</span>}
    </li>
  );
}

function SkippedRows() {
  return (
    <li aria-hidden="true" className="pl-12 text-secondary">
      …
    </li>
  );
}

function AsideList({ entries, loggedIn }: { entries: RankingEntry[]; loggedIn: boolean }) {
  const top = entries.slice(0, TOP_COUNT);
  const meIndex = entries.findIndex((entry) => entry.isMe);
  const meBelow = meIndex >= TOP_COUNT ? entries[meIndex] : undefined;

  return (
    <>
      {entries.length === 0 ? (
        <Text>今週はまだ誰も学習記録を付けていません</Text>
      ) : (
        <ol className="flex flex-col gap-1">
          {top.map((entry, i) => (
            <RankingRow key={i} entry={entry} full={false} />
          ))}
          {meIndex > TOP_COUNT && <SkippedRows />}
          {meBelow && <RankingRow entry={meBelow} full={false} />}
        </ol>
      )}
      {loggedIn && meIndex === -1 && (
        <Text color="secondary">今週の学習記録を付けると、ランキングに載ります</Text>
      )}
      <Link href="/study" className="self-start font-bold text-primary underline underline-offset-4">
        すべて見る
      </Link>
    </>
  );
}

function FullList({ entries }: { entries: RankingEntry[] }) {
  if (entries.length === 0) {
    return <Text>今週はまだ誰も学習記録を付けていません</Text>;
  }
  const meBelow = entries.at(RANKING_LIMIT);

  return (
    <ol className="flex flex-col gap-1">
      {entries.slice(0, RANKING_LIMIT).map((entry, i) => (
        <RankingRow key={i} entry={entry} full />
      ))}
      {meBelow && (
        <>
          <SkippedRows />
          <RankingRow entry={meBelow} full />
        </>
      )}
    </ol>
  );
}

export function RankingCard({ full = false }: { full?: boolean }) {
  const { user } = useAuth();
  // ログインを確かめ終わるまでは読まない。人が変わるとキーが変わり、前の人の太字の行が残らない
  const { data: ranking, error } = useSWR(
    user === undefined ? null : ["ranking", user?.email ?? null],
    () => api.ranking(),
  );

  return (
    <Card padding={4}>
      <div className="flex flex-col gap-3">
        <div className="flex flex-wrap items-baseline gap-x-3">
          <Heading level={2}>今週のランキング</Heading>
          {full && ranking && (
            <Text color="secondary">{weekLabel(ranking.weekStart, ranking.weekEnd)}</Text>
          )}
        </div>
        {error ? (
          <Text>ランキングを読み込めませんでした</Text>
        ) : !ranking ? (
          <Skeleton height={160} />
        ) : full ? (
          <FullList entries={ranking.entries} />
        ) : (
          <AsideList entries={ranking.entries} loggedIn={!!user} />
        )}
      </div>
    </Card>
  );
}
