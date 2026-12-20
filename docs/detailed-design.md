# Christmas Gift Roulette 詳細設計書

2026年12月20日 ｜ 第1.2版 ｜ [API仕様](api-specification.md)に対応

## 1. 抽選を先に作る

**目標**　2〜30人の自己割り当てのない全対応を等確率で選ぶ。相互交換を認める。発表順は対応関係とは独立に決める。

1. 参加者IDの一意性と人数を確認する。渡し手の順序を固定し、受取人用に別の配列へIDをコピーする。Goのスライス代入だけでは元の配列を共有するため注意する。
2. 受取人側を一様にシャッフルする。本番は math/rand/v2 の Shuffle を使用。学習用のFisher–Yatesでは末尾 i に対して位置 0〜i を等確率に選ぶ。自分との交換も1回の確定として扱う。
3. 同じ位置のIDが1件でも一致したら、受取人配列全体を再びシャッフルする。直前の配列からでも新しい一様なシャッフルならよい。一致した要素だけを入れ替えない。
4. 一致がなければ各位置からPairを作る。Pair単位で再度シャッフルし、順序を含めて保存する。以後、STOPや再起動では生成し直さない。
5. 上限は100試行。超過時はセッションを開始せず、500 GENERATION_FAILED を返す。参加者入力は保つ。別方式への切り替えは行わない。

各順列の確率は1/n!。採択条件が同じなので、成功した場合は各完全順列が1/Dₙで選ばれる。成功確率は Dₙ/n!、18人で約0.368。期待試行回数は上限なしでも約2.72回。期待時間と作業領域はともに O(n)。上限を設けても成功時の分布は変わらない。

### 円盤の候補をどう決めるか

i は受け渡し確認済み人数。先頭 i ペアを除いた残りについて、渡し手の集合 G、受取人の集合 R を作る。現在の渡し手 g に対して次を行う。

- R から g を除く。候補 r ごとに g→r を仮定し、双方の集合からその1人ずつを除く。
- 残りが0人なら成立。1人なら残る渡し手と受取人が同じ候補だけを除外する。2人以上なら成立する。
- 理由は、2人以上のとき各人が避ける相手は最大1人で、異なる渡し手2人の選択肢を合わせると受取人全員を含むため。自己割り当て以外の禁止条件が増えたら再検討する。
- 候補は参加者ID昇順で返す。未発表のPairの順に並べると将来の情報を漏らす。RESULT_CONFIRMEDでも同じ i から候補を計算するため、減速前後の円盤が一致する。

**例**　済みが3→1、1→4、今回の渡し手が4。Gは{4,2}、Rは{2,3}。4→3では2→2が残るため、候補は2だけ。円盤は1区画で回す。候補は成立可能性を示し、区画の面積が条件付き確率を示すわけではない。

## 2. 型と責務

| 型 | フィールド | 制約 |
|---|---|---|
| Participant | ID int、Name string | 登録順に1〜n。前後の空白を除き1〜10 rune。英字の大文字小文字を無視して一意 |
| Pair | GiverID int、ReceiverID int | 実在する別人。各側に全IDが1度ずつ現れる |
| Session | SessionID string、Participants []Participant、Pairs []Pair、CurrentIndex int、Status SessionStatus | 非空の交換会IDを開始時に新規発行。復元時に再発行しない |
| SessionStatus | stringを基にした定義型 | IDLE、READY、RESULT_CONFIRMED、COMPLETED |
| Service | mu、現在のSession、Storage | 単一プロセスで状態変更を直列化。開始後は名簿・ペアを変更しない |
| Storage | Load() (Session, error)、Save(Session) error | 利用側で定義。IDLEの保存も同じ契約。読込異常と正常な初期状態を区別 |
| StateResponse | SessionID *string、Status、Participants、CurrentIndex、CurrentGiverID *int、CurrentReceiverID *int、CandidateIDs []int、History []Pair | 公開専用。全Pairsを含めない。IDLEではIDがnull。空配列は [] |

保存JSONのキーは sessionId、participants、pairs、currentIndex、status。名前とIDは name、id、ペアは giverId、receiverId。整形して保存。未開始は空ID・空配列・位置0。進行中は0≦i<n、完了はi=n。読込時に全条件を検証する。

## 3. 関数の境界

| 所属 | 関数・メソッド | 入力 → 出力・副作用 |
|---|---|---|
| lottery.go | generatePairs | 一意なID列とシャッフル手段 → 発表順のペア列またはエラー。テスト時は交換順を制御可能にする |
| lottery.go | validatePairs / candidateIDs | 名簿とペアの検証／現在の候補を独立して計算。HTTPやファイルには触れない |
| service.go | normalizeNames / validateSession | 入力名の正規化・検証／復元する状態全体の検証 |
| service.go | Start / Draw / Advance / Reset | APIの入力 → 検証・次状態の保存・Sessionの独立したコピーを返す。状態不一致なら保存しない |
| service.go | Snapshot | ロック中にParticipantsとPairsの配列もコピーし、Sessionを返す |
| response.go | toResponse | Sessionのコピー → StateResponse。全ペアを直接JSON化しない。履歴の長さは確定済みのときのみ i+1、他は i |
| storage.go | JSONStorage.Load / Save | ローカルファイルとSessionの変換。リクエスト由来の保存パスを使わない |
| handler.go | 各APIのハンドラー、decodeJSON | HTTPの解釈、サービス呼び出し、JSON出力。内部パスや生のエラーは返さない |
| main.go、middleware.go | 起動・接続・記録 | 復元、ループバック待受、埋め込み画面配信。ログはメソッド・パス・処理時間を中心にする |

### 3.1 HandlerとServiceの境界

- Handlerは毎回新しいActionRequestにデコードする。CurrentIndexは *int とし、省略・nullなら400。0を指す場合は有効な整数として扱う。必須のSessionIDも確認し、検証した値を渡す。
- Draw(sessionID string, index int) と Advance(sessionID string, index int) は (Session, error) を返す。indexは画面が認識している抽選位置。Serviceは保持中の位置と照合し、相違なら409に対応するエラーを返す。Drawは位置を維持し、Advanceは次状態のCurrentIndexを1増やす。どちらも要求値を書き換える必要はない。
- Start(names []string)、Reset(sessionID string)、Snapshot() も (Session, error) を返す。ServiceはHTTPの型やステータスコードに依存しない。
- 全成功応答をresponse.goのtoResponseに集約する。テストではREADY時に未来のペアが含まれず、結果確定後も今回までしか公開しないことを確認する。

### 3.2 起動と応答

main.goで固定のループバックアドレスを確保してから NewService(storage Storage) (*Service, error) で復元する。Handlerは *Service を共有する。Serviceの更新結果とSnapshotは (Session, error) に統一し、復元状態が不明ならエラーを返す。

handler.go が入力を検証し、response.go の writeJSON、writeError が応答を一度だけ書く。errors.go のセンチネルエラーを errors.Is で識別する。内部原因はコンソールに残し、本文・名簿はログに含めない。

| Serviceのエラー | HTTP | 公開コード |
|---|---|---|
| ErrInvalidNames | 422 | 入力検証の理由により INVALID_COUNT、EMPTY_NAME、NAME_TOO_LONG、DUPLICATE_NAME |
| ErrInvalidState | 409 | INVALID_STATE |
| ErrSessionMismatch | 409 | SESSION_MISMATCH |
| ErrIndexMismatch | 409 | INDEX_MISMATCH |
| ErrGenerationFailed | 500 | GENERATION_FAILED |
| ErrStorage | 500 | STORAGE_ERROR |

ErrInvalidNamesだけでは理由を区別できないため、入力検証エラーに理由を持たせ、UnwrapでErrInvalidNamesを返す。Handlerではerrors.Asで理由を読み取る。エラー文字列を解析しない。

## 4. 状態変更と排他制御

1. HTTP層で本文を解析する。サービスでロックを取得し、状態・セッションID・位置を照合する。GETも同じロックでスナップショットを取得する。
2. 次状態を別に作る。既存スライスの要素を直接変更しない。開始時のみ全ペア生成。Drawは状態だけを確定済みに変え、Advanceが位置を1増やす。最後はCOMPLETEDにし、配列の末尾を越えて参照しない。
3. 保存成功後にメモリを更新し、Snapshotと同じ方法でSessionの独立したコピーを作ってロックを解放する。レスポンス送信はロック外。保存失敗時は成功を通知しない。
4. 同じ回の再送は409。画面はGETで最新状態を確認する。別プロセスにはMutexが効かないため、固定ポートの確保に失敗した2つ目のプロセスは保存処理に入らず終了する。

Serviceの全メソッドは同じ sync.Mutex を使う。ロック中に再びSnapshotを呼ぶと停止する。変更用と返却用には直接 Session.Clone() を使い、Participants と Pairs はそれぞれ slices.Clone で複製する。要素は値型と文字列で構成される。将来スライスなどを要素に加えたら複製方法も見直す。

## 5. 保存と復旧

- Windowsでは実行ファイルを置く書き込み可能な専用フォルダ配下の data/ を使用。開発時はプロジェクト配下を指定。配信・Git・公開デモから除外する。
- 初回だけ幹事が新規セットアップを明示し、既存の保存データがないことを確認してIDLEの state.json を作る。通常起動時の欠損・破損はコンソールに復旧手順を出して起動中止。破損や権限エラー時に空データで上書きしない。
- 同じディレクトリで一時ファイルに次状態を書き、Sync・Close・再読込検証を行う。同一セッションの正常な旧版を別の一時ファイル経由で state.bak に保全した後、本体を置換し再確認。失敗時に元の本体を先に削除しない。
- 置換前の失敗は旧状態を維持。置換後の成否不明時は進行を停止し、再検証できるまでGETも500。置換の結果を検証できない場合はStorageが識別可能なエラーを返す。Serviceはロック内で障害フラグを立て、再起動で検証に成功するまで読み書きを拒否する。Windowsでの置換や電源断時の完全性は保証できない。前後の状態に食い違いがあれば自動的に巻き戻さない。
- リセット時は旧バックアップ・残留一時ファイルを片付け、IDLE保存まで成功を返さない。起動時には古い交換会のバックアップを自動採用しない。
- 本体破損時はサーバー停止後にフォルダを保全。検証済みの同一交換会の旧版と実際の最後の受け渡しを照合する。同一性が確認できるときだけ幹事が手動で state.bak のコピーを state.json として戻し、再起動。バックアップは直前の1世代のみで、開始直後には存在しない場合がある。READYに戻った場合は同じ回を再表示するためにSTOPまで進める。受け渡し済みなら重ねて渡さず確認操作だけ行う。照合不能なら進行を止める。

## 6. HTTPの処理順

API仕様書の5経路を使う。POSTではメディア型、JSONが単一であること、必須項目と型を確認する。currentIndex は0が有効なので欠落と区別する。構文・型違反は400、名簿ルール違反は422、対象や状態の競合は409。成功は開始のみ201、他は200。応答は保存用Sessionを直接渡さずDTOに変換する。

運用上の制約として、リセット直後に旧開始要求が届くケースはセッションIDだけでは防げない。応答不明時は自動再送せずGETで確認し、未解決の間は新規開始しない。
