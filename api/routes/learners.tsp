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
