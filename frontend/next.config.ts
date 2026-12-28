import type { NextConfig } from "next";
import { PHASE_DEVELOPMENT_SERVER } from "next/constants";

export default function config(phase: string): NextConfig {
  return {
    output: "standalone",

    // トピック別の一覧は、以前 /topics/study-method のような URL だった。共有済みのリンクを新しい URL へ移す
    async redirects() {
      return [{ source: "/topics/:slug", destination: "/posts?topic=:slug", permanent: true }];
    },

    // /api を Go へ取り次ぐのは開発のときだけ。本番では ALB が /api/* を Go へ送る。
    // 本番に残すと、ALB のルールを間違えたときに Next.js が localhost:8080 へ取り次ごうとして
    // 失敗し、どこが悪いのか分かりにくくなる。
    async rewrites() {
      if (phase !== PHASE_DEVELOPMENT_SERVER) {
        return [];
      }
      return [
        {
          source: "/api/:path*",
          destination: "http://localhost:8080/api/:path*",
        },
        // 画像は S3 にあり、ローカルには無い。本番の CloudFront から取る。
        // アップロード先も本番と同じバケットなので、ローカルから上げた画像もそこにある。
        {
          source: "/uploads/:path*",
          destination: "https://d18vvdkldxsijp.cloudfront.net/uploads/:path*",
        },
      ];
    },
  };
}
