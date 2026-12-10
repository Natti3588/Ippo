import { RankingCard } from "@/components/RankingCard";
import { StudyCard } from "@/components/StudyCard";

export default function StudyPage() {
  return (
    <main className="mx-auto flex w-full max-w-md flex-1 flex-col gap-6 px-4 py-10">
      <StudyCard headingLevel={1} />
      <RankingCard full />
    </main>
  );
}
