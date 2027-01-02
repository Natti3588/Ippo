import Link from "next/link";
import type { PostSummary } from "@/lib/api";

// 投稿者の名前。未ログインなら authorId が返らないので、リンクにせず文字だけを出す
export function AuthorName({ post }: { post: Pick<PostSummary, "authorId" | "authorName"> }) {
  if (!post.authorId) return <span className="wrap-anywhere">{post.authorName}</span>;

  return (
    <Link href={`/learners/${post.authorId}`} className="wrap-anywhere hover:text-primary hover:underline">
      {post.authorName}
    </Link>
  );
}
