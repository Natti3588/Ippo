namespace Ippo;

@doc("保存した掲示板の画像")
model UploadedImage {
  @doc("投稿本文に挿入する画像のパス。例: /uploads/9d94ddc0-02b5-43f1-96fc-80d3bd01c11c.jpg")
  path: string;
}
