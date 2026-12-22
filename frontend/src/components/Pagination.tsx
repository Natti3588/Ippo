"use client";

import { Pagination as AstryxPagination } from "@astryxdesign/core/Pagination";

export function Pagination({
  page,
  totalPages,
  getPageHref,
}: {
  page: number;
  totalPages: number;
  getPageHref: (page: number) => string;
}) {
  // 1ページしかなければ出さない。範囲外のページでは、最後のページへ戻れるように出す
  if (totalPages <= 1 && page <= 1) return null;

  return (
    <div className="mt-6 flex justify-center">
      <AstryxPagination
        page={page}
        totalPages={totalPages}
        onChange={() => {}}
        getPageHref={getPageHref}
      />
    </div>
  );
}
