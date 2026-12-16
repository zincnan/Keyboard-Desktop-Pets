<h1 align="center">键鼠桌宠</h1>

<p align="center">
  <a href="README.md">English</a> &nbsp;·&nbsp;
  <strong>简体中文</strong> &nbsp;·&nbsp;
  <a href="README.zh-TW.md">繁體中文</a> &nbsp;·&nbsp;
  <a href="README.ja.md">日本語</a> &nbsp;·&nbsp;
  <a href="README.ko.md">한국어</a>
</p>

<p align="center">你敲键盘，它也跟着敲。桌角还坐着两位轮班的小伙伴。</p>

<p align="center">
  <img src="docs/desktop-pets.png" width="920" alt="从左到右是乌萨奇、小八和吉伊，三位桌宠坐在各自的键盘和鼠标前">
</p>

<p align="center">
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases/latest/download/desktop-pet-windows-amd64.exe"><strong>下载 Windows x64</strong></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases/latest/download/desktop-pet-windows-arm64.exe"><strong>下载 Windows ARM64</strong></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases">历史版本</a>
</p>

<p>Intel 或 AMD 电脑选 x64，Windows on ARM 设备选 ARM64。下载后双击 EXE 即可运行。</p>

<p align="center">
  <a href="docs/weekly-report.mp4?raw=true"><img src="docs/weekly-report.jpg" width="540" alt="乌萨奇戴上护士帽，小八和吉伊开着救护车来接写错一个字的周报"></a>
  <br>
  <a href="docs/weekly-report.mp4?raw=true"><strong>▶ 周报急救记</strong></a> &nbsp;·&nbsp; 36 秒 · 简体中文字幕 · 剧情演示
</p>

<h2>一起打字，也能喂零食</h2>

<p>桌宠跟着你按完整的 104 键，鼠标也会同步移动、点击和滚动。左手管主键区，右手在鼠标、方向键和小键盘之间切换。忙完一阵没动静，它还会打个哈欠睡过去。输入仅用于本地动画。</p>

<table>
  <thead>
    <tr><th>想做什么</th><th>怎么操作</th></tr>
  </thead>
  <tbody>
    <tr><td>换乌萨奇、小八或吉伊</td><td><kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>R</kbd></td></tr>
    <tr><td>打招呼或喂零食</td><td>双击桌宠打招呼，<kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>F</kbd> 喂零食</td></tr>
    <tr><td>挪到顺手的地方</td><td>按住鼠标左键拖动</td></tr>
    <tr><td>打开角色、动作、语言和缩放菜单</td><td>右键桌宠或托盘图标，也可以按 <kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>M</kbd></td></tr>
    <tr><td>隐藏或叫回来</td><td><kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>P</kbd></td></tr>
  </tbody>
</table>

<p>在<strong>缩放 → 自定义缩放</strong>中可输入 25% 到 300% 之间的整数百分比。菜单样式可选暖色、深色或 Windows 系统样式。</p>

<p>右键打开<strong>装扮</strong>，悬停试戴头饰或眼饰，点击后为当前角色保存。</p>

<h2>办公助手</h2>

<p>把文件拖给桌宠，或右键打开第一项<strong>办公助手</strong>。想看看小八和吉伊出车？试试让乌萨奇检查周报里的错别字。</p>

<ul>
  <li><strong>本地工具</strong> · 合并或拆分 PDF，将指定页面转成 Word、Excel 或 PNG，压缩或解压 ZIP，也能把文件和文件夹一起移入回收站。打印为 PDF 需要安装 Microsoft Office。</li>
  <li><strong>AI 助手</strong> · 配置兼容 OpenAI 或 Anthropic 的服务后，就能检查 DOCX、TXT 和 Markdown 里的错别字或生成摘要。每份文档发送前都会征求同意。只有查错字时，桌宠才会临时戴上护士帽和口罩。</li>
  <li><strong>AI 转换 PDF</strong> · 选择页码，重建可编辑的 Word 文档或 Excel 表格。可只发送文字及位置，扫描件可用支持图片的模型识别。请对照原件核对结果。</li>
  <li><strong>图片转 Word 或 Excel</strong> · 把截图或照片拖给桌宠，用视觉模型识别文字和表格。Excel 还会附上图片，方便核对数字。</li>
</ul>

<p>新文件保存在原件旁的 <code>乌萨奇事务所</code> 文件夹里。 <a href="docs/office.md">查看用法和隐私说明</a></p>

<details>
  <summary><strong>自己编译和自动发布</strong></summary>
  <p>在装有 Go 1.26.11 或更新版本的 Linux 或 WSL 上运行下面的命令。EXE 和素材署名会写入 <code>dist/</code>。</p>
  <pre>go test ./...
./build.sh</pre>
  <p>推送到 <code>main</code> 后，GitHub Actions 会运行测试、编译两种架构，并把 EXE 和素材署名传到 Releases。上面的下载链接会拿到最新成功发布的版本。</p>
</details>

<details>
  <summary><strong>角色与素材署名</strong></summary>
  <p>乌萨奇、小八和吉伊由 Nagano 创作。桌前坐姿由 ImageGen 参考角色造型绘制，键鼠和手部动画由程序绘制。<a href="https://www.anime-chiikawa.jp/chara.html">动画官方角色介绍</a></p>
  <p>仓库中的旧版蓝色大肥鱼和乌萨奇帧图分别来自 YunYueSama 和 Lelecolele。旧版乌萨奇帧图的上游说明为粉丝自制个人学习、自用素材。<a href="https://github.com/YunYueSama/codex-deepseek-pet/blob/main/codex-deepseek-pet/spritesheet.webp">蓝色大肥鱼帧图</a> · <a href="https://github.com/Lelecolele/pet_chiikawa/tree/main/pets/usagi">旧版乌萨奇帧图</a></p>
  <p>程序的「角色素材署名」菜单也可查看署名。<a href="internal/pet/assets/CREDITS.txt">素材署名</a> · <a href="internal/pet/assets/blue-fish-LICENSE.txt">蓝色大肥鱼素材许可</a></p>
</details>
