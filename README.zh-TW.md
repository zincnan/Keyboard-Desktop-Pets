<h1 align="center">鍵鼠桌寵</h1>

<p align="center">
  <a href="README.md">English</a> &nbsp;·&nbsp;
  <a href="README.zh-CN.md">简体中文</a> &nbsp;·&nbsp;
  <strong>繁體中文</strong> &nbsp;·&nbsp;
  <a href="README.ja.md">日本語</a> &nbsp;·&nbsp;
  <a href="README.ko.md">한국어</a>
</p>

<p align="center">你敲鍵盤，牠也跟著敲。烏薩奇、小八和吉伊輪流在桌面一角陪你。</p>

<p align="center">
  <img src="docs/desktop-pets.png" width="920" alt="從左到右是烏薩奇、小八和吉伊，各自坐在鍵盤和滑鼠前">
</p>

<p align="center">
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases/latest/download/desktop-pet-windows-amd64.exe"><strong>下載 Windows x64</strong></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases/latest/download/desktop-pet-windows-arm64.exe"><strong>下載 Windows ARM64</strong></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases">歷史版本</a>
</p>

<p>Intel 或 AMD 電腦選 x64，Windows on ARM 裝置選 ARM64。下載後連按兩下 EXE 就能執行。</p>

<p align="center">
  <a href="docs/weekly-report.mp4?raw=true"><img src="docs/weekly-report.jpg" width="540" alt="烏薩奇戴上護士帽，小八和吉伊開著救護車來接寫錯字的週報"></a>
  <br>
  <a href="docs/weekly-report.mp4?raw=true"><strong>▶ 週報急救記</strong></a> &nbsp;·&nbsp; 36 秒 · 簡體中文字幕 · 劇情示範
</p>

<h2>一起打字，也能餵點心</h2>

<p>桌寵會跟著你按完整的 104 鍵，也會同步滑鼠的移動、點擊和滾輪操作。左手負責主鍵區，右手在滑鼠、方向鍵和數字鍵盤之間切換。閒置一會兒，牠會打個哈欠再睡著。輸入資訊只在裝置上用來呈現動畫。</p>

<table>
  <thead>
    <tr><th>想做什麼</th><th>怎麼操作</th></tr>
  </thead>
  <tbody>
    <tr><td>切換烏薩奇、小八或吉伊</td><td><kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>R</kbd></td></tr>
    <tr><td>打招呼或餵點心</td><td>連按兩下桌寵打招呼，按 <kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>F</kbd> 餵點心</td></tr>
    <tr><td>移動桌寵</td><td>按住滑鼠左鍵拖曳</td></tr>
    <tr><td>開啟角色、動作、語言和縮放選單</td><td>在桌寵或系統匣圖示上按滑鼠右鍵，也可以按 <kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>M</kbd></td></tr>
    <tr><td>隱藏或叫回桌寵</td><td><kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>P</kbd></td></tr>
  </tbody>
</table>

<p>在<strong>縮放 → 自訂縮放</strong>中可輸入 25% 到 300% 之間的整數百分比。選單可選暖色、深色或 Windows 系統樣式。</p>

<p>按右鍵開啟<strong>裝扮</strong>，將游標移到頭飾或眼飾上即可試戴，點選後會為目前的角色儲存搭配。</p>

<h2>辦公助手</h2>

<p>把檔案拖到桌寵身上，或按右鍵選擇第一項<strong>辦公助手</strong>。想看小八和吉伊出勤？請烏薩奇幫忙檢查週報裡的錯字吧。</p>

<ul>
  <li><strong>本機工具</strong> · 合併或分割 PDF、將指定頁面轉成 Word、Excel 或 PNG、壓縮或解壓縮 ZIP，也能將檔案與資料夾一併移至資源回收筒。列印為 PDF 需要安裝 Microsoft Office。</li>
  <li><strong>AI 助手</strong> · 設定相容於 OpenAI 或 Anthropic 的服務後，即可為 DOCX、TXT 和 Markdown 文件檢查錯字或產生摘要。傳送每份文件前都會徵求同意。只有檢查錯字時，桌寵才會暫時戴上護士帽和口罩。</li>
  <li><strong>AI 轉換 PDF</strong> · 選擇頁碼，重建可編輯的 Word 文件或 Excel 表格。可只傳送文字與位置，掃描文件可交由支援圖片的模型辨識。請對照原件確認結果。</li>
  <li><strong>圖片轉 Word 或 Excel</strong> · 將螢幕截圖或照片拖給桌寵，透過視覺模型辨識文字和表格。Excel 也會附上圖片，方便核對數字。</li>
</ul>

<p>新檔案會存入原檔旁的 <code>乌萨奇事务所</code> 資料夾。辦公助手的對話方塊目前使用簡體中文。 <a href="docs/office.md">使用方式與隱私說明（簡體中文）</a></p>

<details>
  <summary><strong>自行編譯與自動發佈</strong></summary>
  <p>在裝有 Go 1.26.11 或更新版本的 Linux 或 WSL 上執行以下指令。EXE 和素材署名會輸出到 <code>dist/</code>。</p>
  <pre>go test ./...
./build.sh</pre>
  <p>推送到 <code>main</code> 後，GitHub Actions 會執行測試、編譯兩種架構，並把 EXE 和素材署名發佈到 Releases。上方的下載連結會指向最新成功發佈的版本。</p>
</details>

<details>
  <summary><strong>角色與素材署名</strong></summary>
  <p>烏薩奇、小八和吉伊由 Nagano 創作。桌前坐姿由 ImageGen 參考角色造型繪製，鍵盤、滑鼠和手部動畫由程式繪製。<a href="https://www.anime-chiikawa.jp/chara.html">動畫官方角色介紹</a></p>
  <p>這個儲存庫裡的舊版藍色大肥魚和烏薩奇動畫素材分別來自 YunYueSama 和 Lelecolele。舊版烏薩奇的原始專案將素材標示為粉絲自製，供個人學習與自用。<a href="https://github.com/YunYueSama/codex-deepseek-pet/blob/main/codex-deepseek-pet/spritesheet.webp">藍色大肥魚動畫素材</a> · <a href="https://github.com/Lelecolele/pet_chiikawa/tree/main/pets/usagi">舊版烏薩奇動畫素材</a></p>
  <p>也可以在程式的「角色素材署名」選單查看署名。<a href="internal/pet/assets/CREDITS.txt">素材署名</a> · <a href="internal/pet/assets/blue-fish-LICENSE.txt">藍色大肥魚素材授權</a></p>
</details>
