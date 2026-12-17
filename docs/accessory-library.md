# 桌宠饰品库

运行下面的命令，再用浏览器打开 `tmp/previews/accessory-library.html`。用下拉框搭配头饰、眼饰和脸饰，也可以查看全部组合。预览使用桌宠的实际渲染器。

```sh
go run ./cmd/accessory-preview
```

乌萨奇、小八和吉伊各有 14 款头饰、5 款眼饰和 2 款脸饰。预览页可以切换角色。运行桌宠后，在「装扮」的三个子菜单里选择自动、留空或固定饰品。首次使用或某个位置没有保存选择时，该位置默认留空。选择会随角色保存在用户设置中。

三只角色都可以自动听音乐，也可以从「动作 → 听音乐」立即触发。期间角色仍能打字、使用鼠标和换表情。头饰设为自动时，音乐开始会戴上耳机，结束后会恢复原先的头饰。手动选了帽子或留空时，音乐用音符表现。

脸饰可选医用口罩或小卷胡子。吃零食时会暂时摘下口罩。开启剧情动画后，AI 任务会临时使用职业装扮，结束后恢复各栏选择。

## 新增或修改

把透明 PNG 放进 [饰品素材目录](../internal/pet/assets/accessories)，并在 [usagi.json](../internal/pet/assets/accessories/usagi.json) 中添加或编辑一条记录。

[小八](../internal/pet/assets/accessories/hachiware.json)和[吉伊](../internal/pet/assets/accessories/chiikawa.json)的同款饰品沿用乌萨奇配置中对应 `id` 的 PNG、名称和轮换规则，各自设置 `bounds` 和遮挡分界。如果同款帽子需要适配不同耳形，可以单独指定 `sprite`。要给其中一只增加专属款，可以在它的配置中填写完整记录。

| 字段 | 含义 |
| --- | --- |
| `id` | 唯一的饰品标识，也是保存到用户设置中的值 |
| `slot` | `headwear` 对应头饰，`eyewear` 对应眼饰，`facewear` 对应脸饰 |
| `names` | 每种语言的菜单名称，缺省语言使用英文名 |
| `sprite` | 同一目录内的 PNG 文件名 |
| `bounds` | `[x, y, 宽, 高]`，基于角色底图的 1536 × 1024 坐标 |
| `behind_until_y` | 可选的头饰图层分界。该坐标上方绘制在角色背后，耳机用它让长耳朵挡住头梁 |
| `behind_below_y` | 可选的头饰图层分界。该坐标起往下绘制在角色背后，红斗笠用它把后沿放到头后。每件头饰请选择一种分界方向 |
| `brim_drop` | 可选，配合 `behind_below_y` 设置弧形帽檐。后者指定中点高度，`brim_drop` 指定两端比中点低多少像素。省略时沿水平线分层。 |
| `covers_above_y` | 可选的头部遮挡边界。小八与吉伊的高礼帽用它遮住帽檐以上的耳朵 |
| `auto` | 设为 `true` 时参与对应位置的自动轮换 |

包的 `music_headwear` 指定听音乐时使用的头饰 ID。修改后先重新生成预览检查位置，再用 `./build.sh` 把该版本编入两个 Windows EXE。

## 造型参考

- 经典黑墨镜的圆角镜片和斜面反光参考用户提供的乌萨奇造型图。
- 帽子贴着耳根的戴法参考[面包店乌萨奇官方挂件](https://chiikawamarket.jp/products/4571609335252)。
- 头梁绕过兔耳、耳罩贴在脸两侧的戴法参考[兔子「むぎ」LINE 贴图](https://store.line.me/stickershop/product/38397810/ja)。
