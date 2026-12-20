# Christmas Gift Roulette API仕様書

2026年12月20日 ｜ 要件定義書 1.2 ｜ 例示の名簿は架空

## 1. 通信規約

画面と同じローカルサーバーの相対パスを使う。POSTの本文と全応答はUTF-8のJSON。キーはcamelCase。成功時は保存後の公開状態を返す。GETは状態を変えない。状態の再取得時に古い応答を使わないよう、APIの応答は `Cache-Control: no-store` とする。

| ID | メソッドとパス | 要求 | 条件と成功応答 |
|---|---|---|---|
| API-001 | GET /api/session | 本文なし | 正常に復元できた全状態で200。未開始もIDLEを返す |
| API-002 | POST /api/session | 名前の配列 | IDLEのみ。全ペア生成・保存後201、READY |
| API-003 | POST /api/session/draw | セッションIDと位置 | READYのみ。確定後200、RESULT_CONFIRMED。位置は維持 |
| API-004 | POST /api/session/advance | セッションIDと位置 | RESULT_CONFIRMEDのみ。確認後200、位置を1増やしREADYまたはCOMPLETED |
| API-005 | DELETE /api/session?sessionId=a8f3c921 | クエリに対象ID、本文なし | 対象が現在の交換会と一致する場合に初期化。200、IDLE |

セッションIDは例示用。API-005で対象がすでにない場合は409とし、GETでIDLEを確認する。リセットは幹事の確認後のみ送信する。

## 2. リクエスト例

抽選開始。前後の空白を除き、名前は1〜10 rune、英字の大小を区別せず重複禁止。2〜30人。IDはGoで発行する。

```json
{"participants":["あおい","ゆい","はる","りん"]}
```

抽選確定・進行。画面に表示しているセッションのIDと0始まりの位置を送る。受取人をクライアントから指定しない。

```json
{"sessionId":"a8f3c921","currentIndex":0}
```

POSTは application/json（charset指定可）で単一のJSONオブジェクトを送る。participantsの欠落・nullは400、空配列は422。操作対象のsessionIdは空にできない。currentIndexの欠落・null・型違いは400、0は有効。正しい型で現在位置と異なれば409。

## 3. 共通成功応答

1人目の結果確定直後の例。あおいからはるへの受け渡しを幹事が確認するまで位置は0のまま。

```json
{
  "sessionId":"a8f3c921",
  "status":"RESULT_CONFIRMED",
  "participants":[
    {"id":1,"name":"あおい"},
    {"id":2,"name":"ゆい"},
    {"id":3,"name":"はる"},
    {"id":4,"name":"りん"}
  ],
  "currentIndex":0,
  "currentGiverId":1,
  "currentReceiverId":3,
  "candidateIds":[2,3,4],
  "history":[{"giverId":1,"receiverId":3}]
}
```

未開始・リセット直後の例。セッションIDは未開始のみnullとする。

```json
{"sessionId":null,"status":"IDLE","participants":[],"currentIndex":0,"currentGiverId":null,"currentReceiverId":null,"candidateIds":[],"history":[]}
```

| 状態 | 位置 i | 渡し手ID | 受取人ID | 候補ID | 履歴件数 |
|---|---|---|---|---|---|
| IDLE | 0 | null | null | 空 | 0 |
| READY | 0〜人数−1 | 今回 | null | 今回の候補 | i |
| RESULT_CONFIRMED | 0〜人数−1 | 今回 | 今回 | 確定直前と同じ順序 | i+1 |
| COMPLETED | 人数 | null | null | 空 | 人数 |

- 参加者は開始後に全員分を返す。配列は空でも [] を返す。渡し手と受取人のIDはGoの公開用DTOで *int を使う。
- 候補は過去の確定結果と今回の渡し手から求め、残りも全員成立する相手に絞る。ID昇順で返す。候補が1人でも円盤を回す。保存用の全ペアや未発表の順番は返さない。
- 履歴は確定順。演出が終わるまで履歴を開けない。更新により結果表示が途切れたらGETで同じ結果へ戻る。

## 4. エラー

```json
{"error":{"code":"DUPLICATE_NAME","message":"参加者名が重複しています。別の表示名を入力してください。"}}
```

| HTTP | code | 画面の対応 |
|---|---|---|
| 400 | INVALID_REQUEST | JSON構文、必須項目、型を確認。位置0と欠落を区別 |
| 404 | NOT_FOUND | パスを確認 |
| 405 | METHOD_NOT_ALLOWED | メソッドを確認。サーバーはAllowを返す |
| 409 | INVALID_STATE、INDEX_MISMATCH、SESSION_MISMATCH | GETで現在の交換会と進行状況を再確認 |
| 415 | UNSUPPORTED_MEDIA_TYPE | POSTのContent-Typeを確認 |
| 422 | INVALID_COUNT、EMPTY_NAME、NAME_TOO_LONG、DUPLICATE_NAME | 入力を保持して修正を案内 |
| 500 | GENERATION_FAILED | 100回の試行で組み合わせが成立しなかった。名簿を保持し、開始を再度選べるようにする |
| 500 | STORAGE_ERROR | 進行を止め、復旧後に状態を再取得 |

## 5. 応答が届かなかったとき

1. 進行操作を無効化し、状態変更の要求を自動再送しない。
2. GETで状態を取得する。失敗が続く間は「状態を確認できません。サーバーの起動を確認し、状態を再取得してください」と表示する。
3. 同じセッションの同じ回で確定済みなら、その結果を表示する。位置が進んでいれば新しい位置を使う。別セッションへ過去の操作を引き継がない。
4. 以前の要求がまだ処理中ならGETが先に届く場合もある。Go側は変更ごとにロック内で状態・対象ID・位置を再検証する。競合時は409後に再取得する。

**制約**　開始前にはセッションIDがない。リセット後のIDLEへ遅れて届く古い開始要求はこの方式だけでは識別できない。開始の応答が不明な間は新規開始を重ねず、状態確認を優先する。全要求の一度限りの実行を保証する仕様ではない。

保存の成否が分からないときはGETも500 STORAGE_ERRORとし、再起動と保存状態の検証まで進行を止める。内部例外やファイルパスは応答に含めない。
