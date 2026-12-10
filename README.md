# 桌面宠物

Windows 桌宠默认显示乌萨奇的横向桌面，也可以切换到蓝色大肥鱼。角色和键鼠一直出现在画面里。标准 104 键朝向角色，包括独立功能键、方向键和数字小键盘。

在其他窗口操作键鼠时，对应的键帽和按钮同步按下、保持和恢复。左手接近主键，组合键的各个键帽分别响应。移动、点击和滚动由右手和鼠标演示，可以与左手动作同时播放。打字时，乌萨奇的身体和椅子固定在桌前。输入仅以物理位置及当前按压状态保留在内存，用于驱动画面。

| 操作 | 效果 |
| --- | --- |
| 单击、双击宠物 | 弹跳、打招呼 |
| 按住左键拖动宠物 | 更换位置 |
| 右键宠物或托盘图标 | 选择角色、喂食、暂停全局互动、调整大小或退出 |
| `Ctrl+Alt+M` | 打开菜单，用方向键和 Enter 操作 |
| `Ctrl+Alt+R` | 切换角色 |
| `Ctrl+Alt+P` | 隐藏或显示宠物 |
| `Ctrl+Alt+F` | 喂零食 |

键盘和鼠标的动作与眨眼、打招呼、喂食等角色动作独立播放。约 24 秒无输入会打哈欠，约 27 秒会睡着。角色、位置、大小和暂停状态保存到 `%APPDATA%\DesktopPet\settings.json`。

## 在 Linux 或 WSL 上编译

在装有 Go 1.23.4 或更高版本的终端执行下面的命令。

```sh
./build.sh
go test ./...
```

输出位于 `dist/`。普通 Intel 或 AMD Windows 机器运行 `desktop-pet-windows-amd64.exe`，Windows on ARM 机器运行 `desktop-pet-windows-arm64.exe`。

## 代码结构

- `internal/pet/keyboard.go` 和 `input.go` 定义物理键位、按住和释放状态，并计算手的位置。
- `internal/pet/render.go`、`arms.go` 和 `input_visuals.go` 绘制桌面、角色、手和键鼠。
- `main_windows.go` 和 `controls_windows.go` 负责 Windows 窗口、托盘、键鼠及菜单。添加角色时沿用同一组动作状态，并为该角色绘制自己的姿态。

## 角色素材

- 蓝色大肥鱼采用 YunYueSama 的 [DeepSeek Q 版鲸鱼娘帧图](https://github.com/YunYueSama/codex-deepseek-pet/blob/main/codex-deepseek-pet/spritesheet.webp)。
- 乌萨奇原角色由 Nagano 创作。当前桌前坐姿以确认过的样图为参考，由 ImageGen 生成可用于动画的底图，双手和键鼠由程序分层绘制。旧版帧图来自 Lelecolele 的 [乌萨奇桌宠素材](https://github.com/Lelecolele/pet_chiikawa/tree/main/pets/usagi)，上游标注为粉丝自制个人学习、自用素材。

完整素材署名和许可文本随构建输出，程序的「角色素材署名」菜单也可查看。
