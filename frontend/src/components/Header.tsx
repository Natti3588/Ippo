"use client";

import { Suspense } from "react";
import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { Badge } from "@astryxdesign/core/Badge";
import { Button } from "@astryxdesign/core/Button";
import { DropdownMenu } from "@astryxdesign/core/DropdownMenu";
import { Icon } from "@astryxdesign/core/Icon";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { useUnreadCount } from "@/lib/messages";
import { BOARD_HREF } from "@/lib/topics";

export function Header() {
  const { user, setUser } = useAuth();
  const unread = useUnreadCount();
  const menuLabel = unread ? `メニュー、未読のある会話 ${unread}件` : "メニュー";
  const router = useRouter();

  async function logout() {
    try {
      await api.logout();
    } finally {
      // 失敗しても手元はログアウトにする。ログイン中の画面が残るほうが困る
      setUser(null);
      router.push("/");
    }
  }

  return (
    <header className="border-b border-border bg-surface">
      <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4">
        <div className="flex items-center gap-6">
          <Link href="/" className="text-lg font-bold text-primary">
            Ippo
          </Link>
          {/* ログイン中のスマホでは、メニューの中に同じリンクがある */}
          <nav className={`items-center gap-5 ${user ? "hidden md:flex" : "flex"}`}>
            <Link href={BOARD_HREF} className="text-secondary hover:text-primary">
              掲示板
            </Link>
            <Link href="/study" className="hidden text-secondary hover:text-primary md:inline">
              学習の記録
            </Link>
            {user && (
              <>
                <Link href="/learners" className="text-secondary hover:text-primary">
                  ユーザー検索
                </Link>
                <Link href="/messages" className="flex items-center gap-1.5 text-secondary hover:text-primary">
                  メッセージ
                  <UnreadBadge count={unread} />
                </Link>
              </>
            )}
          </nav>
        </div>

        {/* ログインを確かめているあいだは出さない。出してから消すとちらつく */}
        {user === undefined ? null : user ? (
          <div className="flex items-center gap-2">
            <Suspense>
              <NewPostButton />
            </Suspense>
            <div className="relative">
              <DropdownMenu
                presentation="adaptive"
                hasChevron={false}
                button={{ label: menuLabel, icon: <Icon icon="menu" />, isIconOnly: true, variant: "ghost" }}
                header={
                  <div className="px-3 py-2">
                    <p className="text-sm text-secondary">ログイン中</p>
                    <p className="font-bold wrap-anywhere">{user.displayName} さん</p>
                  </div>
                }
                items={[
                  { label: "掲示板", href: BOARD_HREF },
                  { label: "学習の記録", href: "/study" },
                  { label: "ユーザー検索", href: "/learners" },
                  { label: "メッセージ", href: "/messages", endContent: <UnreadBadge count={unread} /> },
                  { label: "設定", href: "/settings" },
                  { type: "divider" },
                  { label: "ログアウト", onClick: logout },
                ]}
              />
              {/* スマホではメニューを開くまで「メッセージ」が見えないので、ボタンにも数を出す */}
              {!!unread && (
                <span aria-hidden className="pointer-events-none absolute -top-1.5 -right-2 md:hidden">
                  <Badge label={unread} variant="info" />
                </span>
              )}
            </div>
          </div>
        ) : (
          <div className="flex items-center gap-2">
            <Button label="ログイン" href="/login" variant="ghost" />
            <Button label="はじめる" href="/signup" variant="primary" />
          </div>
        )}
      </div>
    </header>
  );
}

// 掲示板でトピックを選んでいるときは、そのトピックを選んだ状態で投稿の画面を開く
function NewPostButton() {
  const pathname = usePathname();
  const topic = useSearchParams().get("topic");
  const href =
    pathname === BOARD_HREF && topic ? `/posts/new?topic=${encodeURIComponent(topic)}` : "/posts/new";
  return <Button label="投稿する" href={href} variant="primary" />;
}

function UnreadBadge({ count }: { count: number | undefined }) {
  if (!count) return null;
  return (
    <>
      <Badge label={count} variant="info" aria-hidden />
      <span className="sr-only">未読のある会話 {count}件</span>
    </>
  );
}
