# JavaScriptの読み方

まず frontend/index.html を開き、type="module" の script から frontend/js/main.js に進みます。HTMLを直接開くと API が使えないため、GoのURLで確認します。

## 登録から結果まで

1. main.js の sync が api.js の request を await してから show を呼びます。async関数はPromiseを返し、awaitの間もブラウザは描画を続けます。state はサーバーの応答、phase はブラウザ側の操作段階です。
2. ui.js の register は配列 names をイベントハンドラーから共有します。const は変数自体の再代入を禁じますが配列の要素は更新できます。Set の has と add がGoで使った重複判定に相当します。参加者名は textContent で挿入します。
3. confirmNames が渡すコールバックはクリック時に change を実行します。fetch はHTTPの409や500でも応答を返すので response.ok を調べます。通信エラーでは更新要求を繰り返さずGETで照合します。
4. play は候補のID順で円盤を作ります。クリックとスペースの両方が action に到達します。locked で通信と演出中の入力を抑止し、キーの長押しは repeat で除きます。
5. roulette.js の wheel はSVGの扇形と名前を同じグループに入れます。requestAnimationFrame の時刻から回転角を計算すると、描画頻度が変わっても回転速度を保てます。
6. STOP後、区画の中心角は (位置+0.5)×360÷候補数です。針が12時なのでこの角の負値まで回転します。例えば4区画の先頭なら中心は45度、停止角は−45度です。1−(1−t)³ の傾きが終端で0になり、減速して見えます。
7. sound.js は発振器の音量を時間と共に下げます。confetti.js はCanvasを消して小片を描き直し、約3秒で終了します。result は受け渡し確認まで進めません。

## 手元での復習

開発者ツールのNetworkで session を絞り込み、回転だけでは通信が発生しないこと、draw で受取人が現れること、advance で currentIndex が増えることを確認します。結果表示で再読み込みし、同じ相手に戻る理由を state と phase の違いから説明してみてください。
