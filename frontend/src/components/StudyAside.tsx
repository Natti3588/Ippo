import { RankingCard } from "@/components/RankingCard";
import { StudyCard } from "@/components/StudyCard";

export function StudyAside() {
  return (
    <div className="flex flex-col gap-6">
      <StudyCard />
      {/* 狭い画面では右の列が投稿の上に出るので、ランキングは /study で見せる */}
      <div className="hidden lg:block">
        <RankingCard />
      </div>
    </div>
  );
}
