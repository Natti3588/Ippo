package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Natti3588/Ippo/backend/internal/api"
	"github.com/Natti3588/Ippo/backend/internal/database"
	"github.com/Natti3588/Ippo/backend/internal/handler"
	"github.com/Natti3588/Ippo/backend/internal/repository"
	"github.com/Natti3588/Ippo/backend/internal/service"
	"github.com/Natti3588/Ippo/backend/internal/storage"
	"github.com/aws/aws-sdk-go-v2/config"
	_ "github.com/go-sql-driver/mysql"
)

// shutdownTimeout は SIGTERM を受けてから、処理中のリクエストを待つ上限。
// SIGTERM とは UNIX系OSにおいてプロセスに終了を穏やかに要求する非同期通知。
const shutdownTimeout = 20 * time.Second

func main() {
	jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler.NewLogHandler(jsonHandler))

	if err := run(logger); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run はサーバーを起動し、終了シグナルを受けて停止するまで待つ。
// os.Exit は defer を実行しないため、エラーは main に返して終了させる。
func run(logger *slog.Logger) error {
	db, err := openDB(logger)
	if err != nil {
		return err
	}
	defer db.Close()

	uploadSvc, err := newUploadService(logger)
	if err != nil {
		return err
	}

	boardRepo := repository.NewBoardRepository(db)
	studyRepo := repository.NewStudyRepository(db)
	authRepo := repository.NewAuthRepository(db)
	learnerRepo := repository.NewLearnerRepository(db)
	messageRepo := repository.NewMessageRepository(db)

	boardSvc := service.NewBoardService(boardRepo)
	studySvc := service.NewStudyService(studyRepo, time.Now)
	authSvc := service.NewAuthService(authRepo)
	learnerSvc := service.NewLearnerService(learnerRepo, studySvc)
	messageSvc := service.NewMessageService(messageRepo)

	// Cookie の Secure は既定で有効にする。
	// ローカルの http で試すときだけ COOKIE_INSECURE=true を明示する。
	// 環境変数名を否定形にしているのは、書き忘れたときに壊れるのが
	// 本番ではなく開発側になるようにするためである。
	secureCookie := os.Getenv("COOKIE_INSECURE") != "true"

	boardHandler := handler.NewBoardHandler(boardSvc, logger)
	authHandler := handler.NewAuthHandler(authSvc, logger, secureCookie)
	studyHandler := handler.NewStudyHandler(studySvc, logger)
	learnerHandler := handler.NewLearnerHandler(learnerSvc, logger)
	messageHandler := handler.NewMessageHandler(messageSvc, logger)
	authMiddleware := handler.NewAuthMiddleware(authSvc, logger)
	uploadHandler := handler.NewUploadHandler(uploadSvc, logger)
	h := handler.NewServer(boardHandler, authHandler, uploadHandler, studyHandler, learnerHandler, messageHandler)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/healthz", handler.Health)

	// BaseURL でルートの先頭に /api を付ける。
	router := api.HandlerWithOptions(h, api.StdHTTPServerOptions{
		BaseURL:          "/api",
		BaseRouter:       mux,
		Middlewares:      []api.MiddlewareFunc{authMiddleware.Attach},
		ErrorHandlerFunc: handler.ParamErrorHandler(logger),
	})

	// アクセスログは ServeMux の外側に巻く。
	root := handler.AccessLog(logger)(handler.Recover(logger)(router))
	root = handler.RequestID(root)

	// 読み取り時に上限を超えた場合の応答は各ハンドラーで決める。
	root = handler.LimitBody(root)

	// API は利用者ごとに中身が変わるので、CloudFront にもブラウザにもキャッシュさせない。
	root = handler.NoStore(root)

	// タイムアウトはすべて明示する。http.Server のゼロ値は「無制限」であり、
	// http.ListenAndServe はゼロ値の Server を作る。
	// 書かないことが「無制限を選ぶ」ことになるため、4つとも値を置く。
	//
	// 値を環境変数にしないのは、設定を忘れた環境が無制限に戻るのを防ぐため。
	srv := &http.Server{
		Addr:    ":8080",
		Handler: root,

		// ヘッダは常に一瞬で届くべきなので、ボディとは別に短く締める。
		// 1バイトずつヘッダを送り続ける接続（Slowloris）をここで落とす。
		ReadHeaderTimeout: 5 * time.Second,

		// ボディ込みの読み取り時間。
		ReadTimeout: 15 * time.Second,

		// レスポンスを極端に遅く受け取るクライアントで接続を掴まれないようにする。
		WriteTimeout: 15 * time.Second,

		// keep-alive で居座る接続を切る。
		IdleTimeout: 70 * time.Second,
	}

	// SIGTERM（ECS がタスクを止めるときに送る）と Ctrl+C を受け取る。
	// signal.NotifyContext は、シグナルが来たら ctx をキャンセルする。
	shutdownSignal, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ListenAndServe は待ち受けている間ブロックするので、別の goroutine で動かす。
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.ListenAndServe()
	}()

	logger.Info("server started", "addr", srv.Addr)

	select {
	case err := <-serveErr:
		// 待ち受けそのものに失敗した（ポートが使用中など）。
		return err

	case <-shutdownSignal.Done():
		// stop() でシグナルの捕捉を解除する。
		// これにより、2回目の SIGTERM や Ctrl+C は既定の動作（即終了）に戻る。
		// シャットダウンが長引いたときに、利用者が強制終了できる余地を残す。
		stop()
		logger.Info("shutdown started", "timeout", shutdownTimeout.String())
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown timed out: %w", err)
	}

	logger.Info("shutdown completed")
	return nil
}

// openDB はマイグレーションを適用し、接続を確かめた DB を返す。
func openDB(logger *slog.Logger) (*sql.DB, error) {
	// ローカルの Docker Compose では DATABASE_URL を使い、
	// ECS では DB_* の5つの環境変数から DSN を組み立てる。
	rawDSN, err := database.DSNFromEnv()
	if err != nil {
		return nil, fmt.Errorf("接続情報が足りません: %w", err)
	}

	if err := database.Migrate(rawDSN); err != nil {
		return nil, fmt.Errorf("マイグレーションに失敗: %w", err)
	}
	logger.Info("migration applied")

	dsn, err := database.AppDSN(rawDSN)
	if err != nil {
		return nil, fmt.Errorf("DSNの解析に失敗: %w", err)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		// ドライバの初期化エラーには接続情報が含まれうるため、ラップしない。
		return nil, errors.New("接続プールの作成に失敗")
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("データベースに接続できません: %w", err)
	}
	logger.Info("database connected")
	return db, nil
}

// newUploadService は画像を保存するサービスを返す。
// UPLOAD_BUCKET がなければ、画像を使えないサービスを返す。
func newUploadService(logger *slog.Logger) (*service.UploadService, error) {
	bucket := os.Getenv("UPLOAD_BUCKET")
	if bucket == "" {
		logger.Warn("画像は使えない状態で起動する")
		return service.NewUploadService(nil), nil
	}

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		return nil, fmt.Errorf("AWSの接続設定の読み込みに失敗しました: %w", err)
	}
	return service.NewUploadService(storage.NewS3Store(cfg, bucket)), nil
}
