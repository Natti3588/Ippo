import Link from "next/link";
import { Badge } from "@astryxdesign/core/Badge";
import type { ConversationSummary } from "@/lib/api";
import { formatDateTime } from "@/lib/format";

export function ConversationItem({ conversation }: { conversation: ConversationSummary }) {
  const { partner, lastMessagePreview, truncated, lastSentAt, hasUnread } = conversation;

  return (
    <li className="group relative flex flex-col gap-1 border-t border-border py-5 first:border-t-0 first:pt-0 last:pb-0">
      <div className="flex items-start justify-between gap-3">
        <Link
          href={`/messages/${partner.id}`}
          className="min-w-0 text-lg font-bold text-primary wrap-anywhere group-hover:underline after:absolute after:inset-0"
        >
          {partner.displayName}
        </Link>
        {hasUnread && <Badge label="未読" variant="info" className="mt-1 shrink-0" />}
      </div>
      <p className={`wrap-anywhere ${hasUnread ? "font-bold text-primary" : "text-secondary"}`}>
        {lastMessagePreview}
        {truncated && "…"}
      </p>
      <time dateTime={lastSentAt} className="text-sm text-secondary">
        {formatDateTime(lastSentAt)}
      </time>
    </li>
  );
}
