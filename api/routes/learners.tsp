using Http;

namespace Ippo;

@route("/goals")
namespace Goals {
  @doc("選べる学習目標の一覧を取得する")
  @get
  op list(): LearningGoal[] | InternalServerErrorProblem;
}

@route("/me/profile")
namespace Profile {
  @doc("自分の学習目標と自己紹介を取得する")
  @get
  @useAuth(SessionAuth)
  op get(): MyProfile | UnauthorizedProblem | InternalServerErrorProblem;

  @summary("自分の学習目標と自己紹介を保存する")
  @doc("送った内容で全体を置き換える。 前に選んでいて、今回送らなかった学習目標は外れる")
  @put
  @useAuth(SessionAuth)
  op update(@body request: UpdateMyProfileRequest):
    | MyProfile
    | BadRequestProblem
    | UnauthorizedProblem
    | InternalServerErrorProblem;
}

@route("/learners")
namespace Learners {
  @summary("学習目標で学習者を探す")
  @doc("指定した学習目標を選んでいる学習者を返す。 検索した学習者自身は含まない。 存在しない学習目標なら 400")
  @get
  @useAuth(SessionAuth)
  op list(...SearchLearnersQuery):
    | LearnerPage
    | BadRequestProblem
    | UnauthorizedProblem
    | InternalServerErrorProblem;

  @summary("学習者のプロフィールを取得する")
  @doc("自分のプロフィールも取得できる。 学習目標を1つも選んでいない学習者のプロフィールもある")
  @route("{learnerId}")
  @get
  @useAuth(SessionAuth)
  op get(@path learnerId: uuid):
    | LearnerProfile
    | BadRequestProblem
    | UnauthorizedProblem
    | NotFoundProblem
    | InternalServerErrorProblem;
}
