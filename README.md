<h1 align="center">Keyboard Desktop Pets</h1>

<p align="center">
  <strong>English</strong> &nbsp;·&nbsp;
  <a href="README.zh-CN.md">简体中文</a> &nbsp;·&nbsp;
  <a href="README.zh-TW.md">繁體中文</a> &nbsp;·&nbsp;
  <a href="README.ja.md">日本語</a> &nbsp;·&nbsp;
  <a href="README.ko.md">한국어</a>
</p>

<p align="center">When you type, your desktop pet types along. Usagi, Hachiware, and Chiikawa take turns keeping you company.</p>

<p align="center">
  <img src="docs/desktop-pets.png" width="920" alt="Usagi, Hachiware, and Chiikawa, from left to right, each with a keyboard and mouse">
</p>

<p align="center">
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases/latest/download/desktop-pet-windows-amd64.exe"><strong>Download for Windows x64</strong></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases/latest/download/desktop-pet-windows-arm64.exe"><strong>Download for Windows ARM64</strong></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases">Release history</a>
</p>

<p>Choose x64 for an Intel or AMD PC, or ARM64 for a Windows on ARM device. Double-click the downloaded EXE to get started.</p>

<p align="center">
  <a href="docs/weekly-report.mp4?raw=true"><img src="docs/weekly-report.jpg" width="540" alt="Usagi wears a nurse cap as Hachiware and Chiikawa arrive by ambulance to rescue a weekly report."></a>
  <br>
  <a href="docs/weekly-report.mp4?raw=true"><strong>▶ Weekly Report Rescue</strong></a> &nbsp;·&nbsp; 36 seconds · Simplified Chinese captions · Stylized demo
</p>

<h2>Type together, take a snack break</h2>

<p>Your pet mirrors all 104 keys, along with your mouse movements, clicks, and scrolling. Its left paw handles the main keyboard, and its right paw switches between the mouse, arrow keys, and number pad. Leave it idle for a bit and it yawns, then falls asleep. Input stays on your device and drives the animation.</p>

<table>
  <thead>
    <tr><th>What you want to do</th><th>How to do it</th></tr>
  </thead>
  <tbody>
    <tr><td>Switch between Usagi, Hachiware, and Chiikawa</td><td><kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>R</kbd></td></tr>
    <tr><td>Say hello or give a snack</td><td>Double-click the pet to say hello, or press <kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>F</kbd> for a snack</td></tr>
    <tr><td>Move the pet</td><td>Click and drag with the left mouse button</td></tr>
    <tr><td>Open the character, action, language, and scale menus</td><td>Right-click the pet or tray icon, or press <kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>M</kbd></td></tr>
    <tr><td>Hide or bring back the pet</td><td><kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>P</kbd></td></tr>
  </tbody>
</table>

<p>Choose <strong>Scale → Custom scale</strong> to enter any whole percentage from 25% to 300%. The menu also offers warm, dark, and Windows system styles.</p>

<p>Right-click your pet and open <strong>Accessories</strong>. Hover to try on a hat or glasses, then click to save the look for that pet.</p>

<h2>Office assistant</h2>

<p>Drop a file onto your pet or right-click and choose <strong>Office assistant</strong>. Ask Usagi to proofread your weekly report and watch Hachiware and Chiikawa pull up in an ambulance.</p>

<ul>
  <li><strong>Local tools</strong> · Merge or split PDFs, convert pages to Word, Excel, or PNG, create or extract ZIP archives, and move files and folders to the Recycle Bin. Printing to PDF requires Microsoft Office.</li>
  <li><strong>AI assistant</strong> · Configure an OpenAI-compatible or Anthropic-compatible service to proofread or summarize DOCX, TXT, and Markdown files. The app asks before sending each document. Only proofreading brings out the nurse cap and mask.</li>
  <li><strong>AI PDF conversion</strong> · Rebuild editable Word documents or Excel tables from selected pages. Choose text only, or send page images to a vision model for scans. Check the result against the original.</li>
  <li><strong>Image to Word or Excel</strong> · Drop a screenshot or photo onto your pet. A vision model turns the image into an editable document or spreadsheet. Excel includes a reference image so you can check the numbers.</li>
</ul>

<p>New files go into <code>乌萨奇事务所</code> beside the original. Office dialogs are in Simplified Chinese. <a href="docs/office.md">Office guide and privacy notes (Chinese)</a></p>

<details>
  <summary><strong>Build from source and publish releases</strong></summary>
  <p>Run these commands on Linux or WSL with Go 1.26.11 or later. The executables and asset credits will be in <code>dist/</code>.</p>
  <pre>go test ./...
./build.sh</pre>
  <p>Pushes to <code>main</code> trigger GitHub Actions to test and build both architectures, then publish the EXEs and asset credits to Releases. The download links above point to the latest successful release.</p>
</details>

<details>
  <summary><strong>Characters and asset credits</strong></summary>
  <p>Nagano created Usagi, Hachiware, and Chiikawa. ImageGen made the seated sprites based on their character designs. The app draws the keyboard, mouse, and animated paws. <a href="https://www.anime-chiikawa.jp/chara.html">Official anime character guide</a></p>
  <p>The legacy Blue Whale and Usagi sprites in this repository are by YunYueSama and Lelecolele, respectively. The original Usagi sprite project describes its art as fan-made for personal learning and use. <a href="https://github.com/YunYueSama/codex-deepseek-pet/blob/main/codex-deepseek-pet/spritesheet.webp">Blue Whale sprites</a> · <a href="https://github.com/Lelecolele/pet_chiikawa/tree/main/pets/usagi">Legacy Usagi sprites</a></p>
  <p>You can also find the credits in the app menu. <a href="internal/pet/assets/CREDITS.txt">Asset credits</a> · <a href="internal/pet/assets/blue-fish-LICENSE.txt">Blue Whale asset license</a></p>
</details>
