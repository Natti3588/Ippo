"use client";

import { Pagination as AstryxPagination } from "@astryxdesign/core/Pagination";
import type { SortOrder } from "@/lib/api";

export function Pagination({
  basePath,
  sort,
  page,
  totalPages,
}: {
  // 一覧の行き先。/topics/{slug} か /posts
  basePath: string;
  sort: SortOrder;
  page: number;
  totalPages: number;
}) {
  // 1ページしかなければ出さない。範囲外のページでは、最後のページへ戻れるように出す
  if (totalPages <= 1 && page <= 1) return null;

  return (
    <div className="mt-6 flex justify-center">
      <AstryxPagination
        page={page}
        totalPages={totalPages}
        onChange={() => {}}
        getPageHref={(p) => `${basePath}?sort=${sort}&page=${p}`}
      />
    </div>
  );
}
