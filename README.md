# 『かぐやはロボットじゃないもん！』サンプルコード

同人誌『かぐやはロボットじゃないもん！　ゆるく理解するボット対策入門』のサンプルコードです。

## 準備

Go 1.27以降とインターネットへの接続が必要です。コマンドはターミナルに入力し、Enterキーを押して実行します。ターミナルは、Windowsではスタートメニュー、macOSではSpotlight（Command+スペース）で「ターミナル」を検索すると開けます。

### 自分で準備する

1. [Goの公式サイト](https://go.dev/dl/)から、OSとCPUに合うインストーラーをダウンロードしてインストールします。
2. このページの「Code」→「Download ZIP」でサンプルコードをダウンロードして展開します。Gitを使う場合はcloneしても構いません。
3. ターミナルに`cd`（後ろに半角スペース）と入力し、`go.mod`が入っているフォルダーをターミナルの画面にドラッグしてEnterキーを押します。
4. `go version`を実行し、Go 1.27以降のバージョンが表示されたら準備完了です。

## サンプルの一覧

コマンドは`go.mod`が入っているフォルダーで実行します。別のサンプルを起動するときは、先にCtrl+C（macOSでもControl+C）でサーバーを停止してください。

| 章    | コマンド                | `http://127.0.0.1:3000`で開くページ |
| ----- | ----------------------- | ----------------------------------- |
| 第1章 | `go run ./01-start`     | `/menu.html`、`/yakiniku.html`      |
|       | `go run ./02-images`    | `/menu.html`                        |
| 第2章 | `go run ./02-delay`     | `/menu.html`                        |
|       | `go run ./03-slow`      | bombardierでリクエストを送信        |
|       | `go run ./04-busy`      | bombardierでリクエストを送信        |
| 第3章 | `go run ./05-all`       | `/menu.html`                        |
|       | `go run ./06-menu`      | `/menu.html`                        |
|       | `go run ./02-images`    | `/reserve.html`                     |
|       | `go run ./07-reserve`   | `/reserve.html`                     |
| 第4章 | `go run ./02-images`    | `/click.html`                       |
|       | `go run ./07-reserve`   | `/check.html`                       |
|       | `go run ./08-turnstile` | `/reserve.html`、`/check.html`      |

## うまくいかないとき

- **goコマンドが見つからない**: ターミナルを起動し直します。解決しなければ[Goのインストール手順](https://go.dev/doc/install)を確認してください。
- **go.modが見つからない**: 準備の手順3からやり直してください。
- **`go: downloading`と表示される**: 必要なファイルをダウンロードしているので、完了するまでお待ちください。
- **3000番のポートが使用中だと表示される**: 前に起動したサーバー実行中のままになっていませんか？Ctrl+Cで停止してください。

## 画像の出典

いらすとや: [ご飯](https://www.irasutoya.com/2014/11/blog-post_133.html)、[焼肉セット](https://www.irasutoya.com/2020/03/blog-post_2.html)、[冷麺](https://www.irasutoya.com/2013/09/blog-post_9465.html)
