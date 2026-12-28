import { Suspense } from "react";
import { PostBoard } from "@/components/PostBoard";

/** 投稿の一覧。?topic= があれば、そのトピックの投稿だけを出す。 */
export default function PostsPage() {
  // PostBoard は useSearchParams を使うので Suspense で包む。
  return (
    <Suspense>
      <PostBoard />
    </Suspense>
  );
}
