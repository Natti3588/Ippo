import Link from "next/link";
import { RankingCard } from "@/components/RankingCard";
import { StudyCard } from "@/components/StudyCard";

export function StudyAside() {
  return (
    <div className="flex flex-col gap-6">
      <StudyCard />
      {/* 狭い画面では右の列が投稿の上に出るので、ランキングは /study で見せる */}
      <Link
        href="/study"
        className="self-start font-bold text-primary underline underline-offset-4 lg:hidden"
      >
        今週のランキングを見る
      </Link>
      <div className="hidden lg:block">
        <RankingCard />
      </div>
    </div>
  );
}
