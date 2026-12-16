<h1 align="center">キーボードデスクトップペット</h1>

<p align="center">
  <a href="README.md">English</a> &nbsp;·&nbsp;
  <a href="README.zh-CN.md">简体中文</a> &nbsp;·&nbsp;
  <a href="README.zh-TW.md">繁體中文</a> &nbsp;·&nbsp;
  <strong>日本語</strong> &nbsp;·&nbsp;
  <a href="README.ko.md">한국어</a>
</p>

<p align="center">あなたがキーを打つと、画面のすみで一緒にタイピング。うさぎ、ハチワレ、ちいかわが交代でおともします。</p>

<p align="center">
  <img src="docs/desktop-pets.png" width="920" alt="左からうさぎ、ハチワレ、ちいかわ。それぞれキーボードとマウスの前に座っています">
</p>

<p align="center">
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases/latest/download/desktop-pet-windows-amd64.exe"><strong>Windows x64 版をダウンロード</strong></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases/latest/download/desktop-pet-windows-arm64.exe"><strong>Windows ARM64 版をダウンロード</strong></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases">過去のリリース</a>
</p>

<p>Intel または AMD 搭載の PC は x64 版、Windows on ARM の端末は ARM64 版を選んでください。ダウンロードした EXE をダブルクリックするだけで起動します。</p>

<p align="center">
  <a href="docs/weekly-report.mp4?raw=true"><img src="docs/weekly-report.jpg" width="540" alt="ナースキャップをかぶったうさぎと、週報を迎えに救急車で駆けつけるハチワレとちいかわ"></a>
  <br>
  <a href="docs/weekly-report.mp4?raw=true"><strong>▶ 週報を救え！</strong></a> &nbsp;·&nbsp; 36 秒 · 簡体字中国語字幕 · 演出を加えたデモ
</p>

<h2>一緒にタイピング、ときどきおやつ</h2>

<p>104 キーすべてに対応し、マウスの移動やクリック、スクロールにも反応します。左手はメインキーを担当し、右手はマウスと矢印キー、テンキーを行き来します。しばらく操作がないと、あくびをして眠ります。入力情報は端末内でアニメーションに使われます。</p>

<table>
  <thead>
    <tr><th>できること</th><th>操作</th></tr>
  </thead>
  <tbody>
    <tr><td>うさぎ、ハチワレ、ちいかわを切り替える</td><td><kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>R</kbd></td></tr>
    <tr><td>あいさつする、おやつをあげる</td><td>ダブルクリックであいさつ、<kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>F</kbd> でおやつ</td></tr>
    <tr><td>ペットの位置を変える</td><td>マウスの左ボタンでドラッグ</td></tr>
    <tr><td>キャラクター、アクション、言語、表示倍率のメニューを開く</td><td>ペットやタスクトレイのアイコンを右クリック、または <kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>M</kbd></td></tr>
    <tr><td>ペットを表示・非表示にする</td><td><kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>P</kbd></td></tr>
  </tbody>
</table>

<p><strong>表示倍率 → 倍率を入力</strong>で、25%〜300% の整数を指定できます。メニューの外観は暖色、ダーク、Windows 標準から選べます。</p>

<p>右クリックで<strong>着せ替え</strong>を開くと、帽子やメガネにカーソルを合わせて試着できます。クリックするとキャラクターごとに設定が保存されます。</p>

<h2>事務アシスタント</h2>

<p>ペットにファイルをドロップするか、右クリックして先頭の<strong>事務アシスタント</strong>を選びます。うさぎに週報の誤字チェックを頼むと、ハチワレとちいかわが救急車で駆けつけます。</p>

<ul>
  <li><strong>PC 上でできること</strong> · PDF の結合・分割や指定ページの Word、Excel、PNG への変換、ZIP の圧縮・展開、ファイルやフォルダーのごみ箱への移動ができます。PDF への印刷には Microsoft Office が必要です。</li>
  <li><strong>AI アシスタント</strong> · OpenAI または Anthropic 互換のサービスを設定すると、DOCX、TXT、Markdown の誤字チェックと要約ができます。文書を送る前に毎回確認します。ナースキャップとマスクを着けるのは誤字チェックのときだけです。</li>
  <li><strong>AI で PDF を変換</strong> · 選んだページを編集可能な Word 文書や Excel の表に変換します。文字と位置情報のみを送るか、スキャンしたページの画像を視覚モデルに送るかを選べます。結果は原本と照合してください。</li>
  <li><strong>画像を Word や Excel に変換</strong> · スクリーンショットや写真をペットにドロップすると、画像対応モデルが文字や表を読み取ります。Excel には数値を照合できるように画像も添付します。</li>
</ul>

<p>出力先は元のファイルと同じ場所にある <code>乌萨奇事务所</code> フォルダーです。事務アシスタントのダイアログは現在、簡体字中国語で表示されます。 <a href="docs/office.md">使い方とプライバシーについて（簡体字中国語）</a></p>

<details>
  <summary><strong>ビルドと自動リリース</strong></summary>
  <p>Go 1.26.11 以降が入った Linux または WSL で以下のコマンドを実行してください。EXE と素材のクレジットは <code>dist/</code> に出力されます。</p>
  <pre>go test ./...
./build.sh</pre>
  <p><code>main</code> へプッシュすると、GitHub Actions がテストを実行して両アーキテクチャ向けにビルドし、EXE と素材のクレジットを Releases に公開します。上のダウンロードリンクから、公開済みの最新版を取得できます。</p>
</details>

<details>
  <summary><strong>キャラクターと素材のクレジット</strong></summary>
  <p>うさぎ、ハチワレ、ちいかわの原作者はナガノです。机に座ったイラストはキャラクターデザインを参考に ImageGen で作成し、キーボード、マウス、手のアニメーションはアプリが描画します。<a href="https://www.anime-chiikawa.jp/chara.html">アニメ公式キャラクター紹介</a></p>
  <p>リポジトリに含まれる旧版の青いクジラとうさぎのスプライトは、それぞれ YunYueSama と Lelecolele によるものです。旧版のうさぎの配布元では、個人学習・個人利用向けのファンメイド素材とされています。<a href="https://github.com/YunYueSama/codex-deepseek-pet/blob/main/codex-deepseek-pet/spritesheet.webp">青いクジラのスプライト</a> · <a href="https://github.com/Lelecolele/pet_chiikawa/tree/main/pets/usagi">旧版うさぎのスプライト</a></p>
  <p>アプリのメニューからもクレジットを確認できます。<a href="internal/pet/assets/CREDITS.txt">素材のクレジット</a> · <a href="internal/pet/assets/blue-fish-LICENSE.txt">青いクジラ素材のライセンス</a></p>
</details>
