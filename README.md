# Ippo

Ippo は、英語の勉強法やおすすめの教材を共有し、毎日の学習記録や同じ目標を持つ学習者とのやり取りができる Web アプリです。

[https://natti-web.com](https://natti-web.com) で公開しています。
[掲示板](https://natti-web.com/posts) と [今週のランキング](https://natti-web.com/study) は、会員登録なしで閲覧できます。
公開時間の目安は毎日 11:00〜15:00（日本時間）です。
運用費を抑えるため、時間外はアプリを停止しています。

## 主な機能

- **アカウント・プロフィール**　会員登録・ログイン・ログアウト、名前の変更、学習目標や自己紹介の設定
- **掲示板**　トピックごとの投稿閲覧（人気順・新しい順・古い順）、Markdown での投稿と画像添付、自分の投稿の編集・削除、「いいね」、コメントの投稿・編集・削除
- **学習記録とランキング**　毎日の学習記録、連続学習日数・最長連続学習日数・累計学習日数の確認、今週の学習日数ランキング
- **ユーザー検索**　同じ学習目標を持つユーザーの検索とプロフィールの閲覧
- **メッセージ**　ユーザー同士の 1 対 1 メッセージ、未読確認、ブロック・ブロック解除（初回送信後は相手から返信があるまで続けて送れない制限あり）

## 画面イメージ

![掲示板の投稿一覧と、右側に並ぶ学習記録と今週のランキング](.github/images/board.png)

ログイン後の画面です。投稿や学習記録にはサンプルデータを使っています。

## 使用技術

| 領域 | 使用技術 |
| --- | --- |
| [フロントエンド](frontend/src/app/) | Next.js 16（App Router）、React 19、TypeScript、SWR、React Hook Form、Tailwind CSS |
| [バックエンド](backend/cmd/server/main.go) | Go 1.27、標準ライブラリの `net/http` |
| [API 定義](api/main.tsp) | TypeSpec、OpenAPI、oapi-codegen、openapi-typescript |
| [データベース](backend/internal/database/) | MySQL 8.4、sqlc、golang-migrate |
| [インフラ](infra/) | Terraform、AWS（CloudFront、ALB、ECS Fargate、ECR、RDS、S3、EventBridge、EventBridge Scheduler、Lambda、CloudWatch、SNS） |

## インフラ構成

CloudFront は `/uploads/*` 以外のリクエストを VPC オリジン経由で内部 ALB に送ります。
内部 ALB は `/api/*` を Go API（8080 番）に、それ以外を Next.js（3000 番）に振り分けます。

- **画像の保存**　ブラウザが `POST /api/uploads` で送った画像は、CloudFront と内部 ALB を経由して Go API に届きます。Go API は画像を検証して JPEG に変換し、NAT インスタンス経由で S3 に保存します。
- **画像の表示**　ブラウザが `GET /uploads/*` で画像をリクエストすると、CloudFront はキャッシュにない画像を S3 から取得して配信します。

![Ippo の AWS 構成図。投稿画像は内部 ALB を経由して Go API が S3 に保存し、閲覧時は CloudFront が S3 から取得して配信する。](.github/images/infrastructure.png)

内部 ALB は 2 つのアベイラビリティーゾーン（AZ）にまたがります。ECS タスクとシングル AZ の RDS の配置は一例です。

[EventBridge Scheduler](infra/power.tf) が毎日 10:45 と 15:00（日本時間）に [Lambda](infra/lambda/power/handler.py) を呼び出します。Lambda は NAT インスタンスと RDS を起動・停止し、各 ECS サービスのタスク数を起動時は 1、停止時は 0 に設定します。

[Terraform の定義](infra/)

## ローカルでの起動方法

Docker Compose、Go 1.27.5 以上、Node.js 24 を用意してください。
以下のコマンドはリポジトリのルートから実行します。

### 1. MySQL と Go API

MySQL が接続を受け付けるまで待ってから、Go API を起動します。起動時にマイグレーションが実行されます。

```bash
docker compose up -d --wait db
cd backend
DATABASE_URL='user:password@tcp(localhost:3307)/mydb' COOKIE_INSECURE=true go run ./cmd/server
```

`COOKIE_INSECURE=true` はローカルの HTTP 接続用です。
この手順では `UPLOAD_BUCKET` を設定しないため、AWS の認証情報なしで起動できます。画像のアップロードは使えません。

### 2. フロントエンド

別のターミナルで起動します。

```bash
cd frontend
npm ci
npm run dev
```

[http://localhost:3000](http://localhost:3000) を開きます。
開発時は [Next.js](frontend/next.config.ts) が `/api/*` へのリクエストを `localhost:8080` の Go API に転送します。

## テスト

リポジトリのルートから実行します。通常のテストは MySQL を起動せずに実行できます。

```bash
cd backend
go test ./...
```

リポジトリ層のテストも MySQL に対して実行したい場合は、マイグレーション済みの DB の接続先を `IPPO_TEST_DATABASE_URL` に指定します。

```bash
cd backend
IPPO_TEST_DATABASE_URL='user:password@tcp(localhost:3307)/mydb' go test ./...
```

## CI/CD

`main` 向けのプルリクエストと `main` へのプッシュで [CI](.github/workflows/ci.yaml) が動きます。
Go の静的解析・ビルド・テスト、フロントエンドの静的解析とビルド、TypeSpec のコンパイル、Terraform の書式と構文を確認します。

`main` へのプッシュで CI が通ると、[GitHub Actions](.github/workflows/cd.yaml) が Go と Next.js のコンテナイメージを ECR に登録し、ECS のサービスを更新します。
Terraform の変更は手動で適用します。
