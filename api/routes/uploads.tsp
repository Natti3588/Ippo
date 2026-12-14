using Http;

namespace Ippo;

@route("/uploads")
namespace Uploads {
  @summary("掲示板の画像を1枚保存する")
  @doc("""
    JPEG または PNG の画像をリクエスト本文にそのまま入れて送信する。
    入力は 10 MiB 以下、幅と高さはそれぞれ 8,192 px 以下、総画素数は 1,600 万画素以下とする。
    画像を検証し、長辺が 1,600 px 以下の JPEG として保存してから、投稿本文に挿入するパスを返す。
    画像処理が混み合っているときや保存先を利用できないときは 503 を返す。
    """)
  @post
  @useAuth(SessionAuth)
  op create(
    @header contentType: "image/jpeg" | "image/png",
    @body image: bytes,
  ):
    | (CreatedResponse & Body<UploadedImage>)
    | BadRequestProblem
    | UnauthorizedProblem
    | ContentTooLargeProblem
    | UnsupportedMediaTypeProblem
    | ServiceUnavailableProblem
    | InternalServerErrorProblem;
}
