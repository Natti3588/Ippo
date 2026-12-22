import { Token } from "@astryxdesign/core/Token";
import type { LearningGoal } from "@/lib/api";

export function GoalTags({ goals }: { goals: LearningGoal[] }) {
  return (
    <ul aria-label="学習目標" className="flex flex-wrap gap-1.5">
      {goals.map((goal) => (
        <li key={goal.slug}>
          <Token label={goal.name} size="sm" />
        </li>
      ))}
    </ul>
  );
}
