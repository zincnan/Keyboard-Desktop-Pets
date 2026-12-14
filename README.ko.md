<h1 align="center">키보드 데스크톱 펫</h1>

<p align="center">
  <a href="README.md">English</a> &nbsp;·&nbsp;
  <a href="README.zh-CN.md">简体中文</a> &nbsp;·&nbsp;
  <a href="README.zh-TW.md">繁體中文</a> &nbsp;·&nbsp;
  <a href="README.ja.md">日本語</a> &nbsp;·&nbsp;
  <strong>한국어</strong>
</p>

<p align="center">내가 키를 누르면 화면 한쪽에서 같이 타이핑해요. 우사기, 하치와레, 치이카와가 돌아가며 곁을 지켜 줘요.</p>

<p align="center">
  <img src="docs/desktop-pets.png" width="920" alt="왼쪽부터 우사기, 하치와레, 치이카와가 각자의 키보드와 마우스 앞에 앉아 있는 모습">
</p>

<p align="center">
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases/latest/download/desktop-pet-windows-amd64.exe"><strong>Windows x64 다운로드</strong></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases/latest/download/desktop-pet-windows-arm64.exe"><strong>Windows ARM64 다운로드</strong></a>
  &nbsp;·&nbsp;
  <a href="https://github.com/zincnan/Keyboard-Desktop-Pets/releases">이전 릴리스</a>
</p>

<p>Intel 또는 AMD PC는 x64, Windows on ARM 기기는 ARM64를 선택하세요. 내려받은 EXE를 더블 클릭하면 바로 실행됩니다.</p>

<h2>같이 타이핑하고, 가끔은 간식도</h2>

<p>104개 키 모두에 반응하고 마우스 움직임, 클릭, 스크롤도 따라 해요. 왼손은 키보드의 주 키 영역을 맡고, 오른손은 마우스와 방향키, 숫자 키패드 사이를 오가요. 한동안 입력이 없으면 하품을 하다가 잠들어요. 입력 정보는 기기 안에서 애니메이션을 움직이는 데 쓰여요.</p>

<table>
  <thead>
    <tr><th>하고 싶은 일</th><th>조작 방법</th></tr>
  </thead>
  <tbody>
    <tr><td>캐릭터 바꾸기 (우사기, 하치와레, 치이카와)</td><td><kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>R</kbd></td></tr>
    <tr><td>인사하거나 간식 주기</td><td>펫을 더블 클릭하면 인사, <kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>F</kbd>를 누르면 간식</td></tr>
    <tr><td>펫 위치 옮기기</td><td>마우스 왼쪽 버튼을 누른 채 끌기</td></tr>
    <tr><td>캐릭터, 동작, 언어, 크기 메뉴 열기</td><td>펫이나 시스템 트레이 아이콘을 우클릭하거나 <kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>M</kbd> 누르기</td></tr>
    <tr><td>펫 숨기거나 다시 표시하기</td><td><kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>P</kbd></td></tr>
  </tbody>
</table>

<p><strong>크기 → 크기 직접 입력</strong>에서 25%부터 300%까지 정수로 입력할 수 있어요. 메뉴 스타일은 따뜻한 색상, 어두운 색상, Windows 기본 스타일 중에서 고를 수 있습니다.</p>

<h2>사무 도우미</h2>

<p>파일을 끌어 놓거나 우클릭하면 AI 문서 교정, PDF 병합과 분할, PDF를 Word·Excel·PNG로 변환, ZIP 압축과 해제, 파일과 폴더를 함께 휴지통으로 이동할 수 있습니다. PDF로 인쇄하려면 Microsoft Office가, 교정과 요약에는 AI 서비스가 필요합니다. 대화 상자는 현재 중국어 간체로 표시됩니다.</p>

<details>
  <summary><strong>직접 빌드 및 자동 릴리스</strong></summary>
  <p>Go 1.26.11 이상이 설치된 Linux 또는 WSL에서 아래 명령을 실행하세요. EXE와 리소스 출처는 <code>dist/</code>에 저장됩니다.</p>
  <pre>go test ./...
./build.sh</pre>
  <p><code>main</code>에 푸시하면 GitHub Actions가 테스트를 실행하고 두 아키텍처용으로 빌드한 뒤, EXE와 리소스 출처를 Releases에 게시합니다. 위 다운로드 링크는 가장 최근에 게시된 릴리스를 가리킵니다.</p>
</details>

<details>
  <summary><strong>캐릭터와 리소스 출처</strong></summary>
  <p>우사기, 하치와레, 치이카와의 원작자는 나가노입니다. 캐릭터 디자인을 참고해 ImageGen으로 책상에 앉은 모습을 만들었으며, 키보드와 마우스, 손 애니메이션은 앱에서 그립니다. <a href="https://www.anime-chiikawa.jp/chara.html">애니메이션 공식 캐릭터 소개</a></p>
  <p>저장소에 남아 있는 이전 버전의 파란 고래와 우사기 스프라이트는 각각 YunYueSama와 Lelecolele의 작업입니다. 우사기 스프라이트의 원본 프로젝트는 개인 학습 및 사용을 위한 팬 제작 리소스로 표기하고 있습니다. <a href="https://github.com/YunYueSama/codex-deepseek-pet/blob/main/codex-deepseek-pet/spritesheet.webp">파란 고래 스프라이트</a> · <a href="https://github.com/Lelecolele/pet_chiikawa/tree/main/pets/usagi">이전 버전의 우사기 스프라이트</a></p>
  <p>앱 메뉴에서도 출처를 확인할 수 있습니다. <a href="internal/pet/assets/CREDITS.txt">리소스 출처</a> · <a href="internal/pet/assets/blue-fish-LICENSE.txt">파란 고래 리소스 라이선스</a></p>
</details>
