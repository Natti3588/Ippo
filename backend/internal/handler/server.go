package handler

import "github.com/Natti3588/Ippo/backend/internal/api"

// Server は各機能のハンドラを集約する。
type Server struct {
	*BoardHandler
	*AuthHandler
	*UploadHandler
	*StudyHandler
	*LearnerHandler
	*MessageHandler
}

// Server が api.ServerInterface を実装しているかをコンパイル時に確認する。
var _ api.ServerInterface = (*Server)(nil)

func NewServer(board *BoardHandler, auth *AuthHandler, upload *UploadHandler, study *StudyHandler, learner *LearnerHandler, message *MessageHandler) *Server {
	return &Server{
		BoardHandler: board, AuthHandler: auth, UploadHandler: upload,
		StudyHandler: study, LearnerHandler: learner, MessageHandler: message,
	}
}
