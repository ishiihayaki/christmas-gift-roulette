# ServiceとHTTPの接続

現在のHTTP処理とアプリの起動処理は [demo_http.go](../demo_http.go) にあります。HTTP層を再実装するときも、以下の契約と [結合テスト](../demo_http_test.go) を利用できます。

## 接続する順序

1. ループバックの待受を確保し、初回にだけ JSONStorage{Dir: path} の Init() を呼びます。2回目からは保存先を変えず NewService(store) で読みます。エラー時に初期化すると進行を失うため、そのまま起動を止めます。
2. Handler で *Service を共有します。POSTの currentIndex は *int で読み、nilは400、0は有効です。Serviceに渡すときに値へ戻します。
3. 各メソッドの戻り値は (Session, error) です。スナップショットは独立したコピーです。ロックを取るのはService側です。
4. 応答用の構造体で公開範囲を限定します。Session全体をJSONにすると未発表の組まで漏れます。candidateIDs(s) は公開可能な候補をID昇順で返します。

| 操作 | Service | 成功 |
|---|---|---|
| GET /api/session | Snapshot() | 200 |
| POST /api/session | Start(names) | 201 |
| POST /api/session/draw | Draw(sessionID, index) | 200 |
| POST /api/session/advance | Advance(sessionID, index) | 200 |
| DELETE /api/session?sessionId=... | Reset(sessionID) | 200 |

公開キーは sessionId、status、participants、currentIndex、currentGiverId、currentReceiverId、candidateIds、history の8つ。履歴件数は currentIndex に結果確定時だけ1を加えます。空配列は []、対象外のIDは null。状態定数は Idle、Ready、ResultConfirmed、Completed です。

errors.Isで ErrInvalidState、ErrSessionMismatch、ErrIndexMismatch は409、ErrStorage と ErrGenerationFailed は500に対応させます。ErrInvalidNames は422で、errors.Asで *NameError の Code と Index を取得できます。詳細は既存のAPI仕様書を参照してください。

## Serviceを読むときのポイント

- Start が新しいIDと全ペアを一度だけ生成します。名前の検証では英字の大小を無視します。30人の上限は normalizeNames にあります。
- step の引数 required は操作前の状態です。Draw は位置を維持し、Advance だけが進めます。同じ操作が重なると、2件目は先行操作の保存後に再検証されます。
- commit は Save が成功してからメモリを更新します。ロック中に Snapshot を再度呼ぶと自己デッドロックになるので直接 Clone します。
- 置換後に保存結果が不明なら ErrUncertain とし、以降は読み書きを止めます。JSON保存は一時ファイルの同期・再読込・同じディレクトリでの置換・再検証を行います。Windowsの電源断時に完全な保存を保証するものではありません。
- TestRaceAndFailure で失敗する保存先を差し込み、同時操作の成功が1件になる理由を追ってみてください。
