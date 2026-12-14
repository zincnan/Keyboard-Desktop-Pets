# 桌宠表情库

运行下面的命令，再打开 `tmp/previews/expression-library.html`。预览使用桌宠的渲染代码，列出当前表情、使用场景和可以放大的画面。

```sh
go run ./cmd/expression-preview
```

在预览页选择乌萨奇、小八或吉伊。表情分别定义在 [乌萨奇](../internal/pet/assets/expressions/usagi.json)、[小八](../internal/pet/assets/expressions/hachiware.json)和 [吉伊](../internal/pet/assets/expressions/chiikawa.json)的配置中。每条记录都需要唯一的 `id`、名称、描述和出现时机。增加一条记录后重新生成预览，就可以检查效果。

| 字段 | 含义 |
| --- | --- |
| `face.focus` | 眼睛收窄、眉毛和嘴角转为专注的程度 |
| `face.smile` | 嘴角抬起、笑眼和短嘴线的程度 |
| `face.doubt` | 眉毛不对称、嘴巴收小的程度 |
| `face.mouth_open` | 嘴巴张开的程度。闭嘴笑把它设为 `0` |
| `face.eye_closure` | 两只眼睛合拢的程度，可以做半睁眼或闭眼笑 |
| `face.wink` | 画面右侧单眼合拢的程度 |
| `face.surprise` | 抬眉、睁圆双眼和收圆嘴形的程度 |
| `face.frown` | 抬高眉心、显出水光和压低嘴角的程度 |
| `idle_weight` | 空闲时抽到该表情的相对权重。`0` 或省略时不参与抽取 |
| `while_typing` | 允许抽到的空闲表情在打字时继续播放 |

脸部参数取值为 `0` 至 `1`，空闲权重取 `0` 至 `100` 的整数。`neutral`、`focused`、`happy`、`curious`、`content`、`sleepy`、`surprised` 对应共有的触发规则，小八和吉伊发呆时使用各自的 `dreamy`。新增表情可以像 `smug` 和 `downcast` 一样使用独立 ID 和正数空闲权重。眨眼、打哈欠和头顶符号可与表情组合。确认后用 `./build.sh` 将表情库编入两个 Windows EXE。
