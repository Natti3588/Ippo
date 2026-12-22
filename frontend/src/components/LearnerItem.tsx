import Link from "next/link";
import { GoalTags } from "@/components/GoalTags";
import type { LearnerSummary } from "@/lib/api";

export function LearnerItem({ learner }: { learner: LearnerSummary }) {
  return (
    <li className="group relative flex flex-col gap-2 border-t border-border py-5 first:border-t-0 first:pt-0 last:pb-0">
      {/* after を行いっぱいに広げ、行のどこを押しても開くようにする。読み上げるリンクの名前は表示名だけになる */}
      <Link
        href={`/learners/${learner.id}`}
        className="text-lg font-bold text-primary wrap-anywhere group-hover:underline after:absolute after:inset-0"
      >
        {learner.displayName}
      </Link>
      <GoalTags goals={learner.goals} />
      {learner.bioPreview && (
        <p className="text-secondary wrap-anywhere">
          {learner.bioPreview}
          {learner.truncated && "…"}
        </p>
      )}
    </li>
  );
}
