package main

import "desktop-pet/internal/pet"

type language string

const defaultLanguage language = "zh-CN"

type menuText struct {
	title, characters, actions, language, scale, appearance   string
	next, greet, snack, pause, resume, inputUnavailable       string
	customScale, reset, show, hide, credits, quit             string
	warm, dark, system                                        string
	scalePrompt, invalidScale, apply, cancel                  string
	resizeError, saveError                                    string
	outfit, headwear, eyewear, facewear, automatic, emptySlot string
	listen, stopMusic                                         string
	names                                                     [3]string
}

var languages = [...]struct {
	id   language
	name string
}{
	{"zh-CN", "简体中文"}, {"zh-TW", "繁體中文"}, {"en", "English"}, {"ja", "日本語"}, {"ko", "한국어"},
}

var translations = map[language]menuText{
	"zh-CN": {
		title: "桌面宠物", characters: "角色", actions: "动作", language: "语言", scale: "缩放", appearance: "菜单样式",
		next: "切换到下一只", greet: "打招呼", snack: "喂零食", pause: "暂停键鼠互动", resume: "恢复键鼠互动",
		inputUnavailable: "全局键鼠输入不可用", customScale: "自定义缩放…", reset: "移回桌面右下角",
		show: "显示宠物", hide: "隐藏宠物", credits: "角色素材署名", quit: "退出",
		warm: "暖色", dark: "深色", system: "Windows 系统样式",
		scalePrompt: "输入缩放比例（%d%%–%d%%）", invalidScale: "请输入范围内的整数百分比。", apply: "应用", cancel: "取消",
		resizeError: "无法调整宠物大小", saveError: "无法保存桌宠设置", names: [3]string{"乌萨奇", "小八", "吉伊"},
		outfit: "装扮", headwear: "头饰", eyewear: "眼饰", facewear: "脸饰", automatic: "自动", emptySlot: "留空",
		listen: "听音乐", stopMusic: "停止听音乐",
	},
	"zh-TW": {
		title: "桌面寵物", characters: "角色", actions: "動作", language: "語言", scale: "縮放", appearance: "選單樣式",
		next: "切換到下一隻", greet: "打招呼", snack: "餵點心", pause: "暫停鍵鼠互動", resume: "恢復鍵鼠互動",
		inputUnavailable: "無法接收全域鍵鼠輸入", customScale: "自訂縮放…", reset: "移回桌面右下角",
		show: "顯示寵物", hide: "隱藏寵物", credits: "角色素材署名", quit: "結束",
		warm: "暖色", dark: "深色", system: "Windows 系統樣式",
		scalePrompt: "輸入縮放比例（%d%%–%d%%）", invalidScale: "請輸入範圍內的整數百分比。", apply: "套用", cancel: "取消",
		resizeError: "無法調整寵物大小", saveError: "無法儲存桌寵設定", names: [3]string{"烏薩奇", "小八", "吉伊"},
		outfit: "裝扮", headwear: "頭飾", eyewear: "眼飾", facewear: "臉飾", automatic: "自動", emptySlot: "留空",
		listen: "聽音樂", stopMusic: "停止聽音樂",
	},
	"en": {
		title: "Desktop Pets", characters: "Characters", actions: "Actions", language: "Language", scale: "Scale", appearance: "Menu style",
		next: "Switch to next pet", greet: "Say hello", snack: "Give a snack", pause: "Pause keyboard and mouse reactions",
		resume: "Resume keyboard and mouse reactions", inputUnavailable: "Global input is unavailable",
		customScale: "Custom scale…", reset: "Move to bottom right", show: "Show pet", hide: "Hide pet", credits: "Asset credits", quit: "Exit",
		warm: "Warm", dark: "Dark", system: "Windows system style",
		scalePrompt: "Enter a scale from %d%% to %d%%.", invalidScale: "Enter a whole percentage in the shown range.", apply: "Apply", cancel: "Cancel",
		resizeError: "Could not resize the pet", saveError: "Could not save Desktop Pets settings", names: [3]string{"Usagi", "Hachiware", "Chiikawa"},
		outfit: "Accessories", headwear: "Headwear", eyewear: "Eyewear", facewear: "Face accessories", automatic: "Automatic", emptySlot: "None",
		listen: "Listen to music", stopMusic: "Stop listening",
	},
	"ja": {
		title: "デスクトップペット", characters: "キャラクター", actions: "アクション", language: "言語", scale: "表示倍率", appearance: "メニューの外観",
		next: "次のキャラクターに切り替え", greet: "あいさつ", snack: "おやつをあげる", pause: "キー・マウスへの反応を一時停止",
		resume: "キー・マウスへの反応を再開", inputUnavailable: "グローバル入力を利用できません",
		customScale: "倍率を入力…", reset: "画面の右下に移動", show: "ペットを表示", hide: "ペットを非表示", credits: "素材のクレジット", quit: "終了",
		warm: "暖色", dark: "ダーク", system: "Windows 標準",
		scalePrompt: "表示倍率（%d%%〜%d%%）を入力してください。", invalidScale: "範囲内の整数を入力してください。", apply: "適用", cancel: "キャンセル",
		resizeError: "ペットのサイズを変更できませんでした", saveError: "設定を保存できませんでした", names: [3]string{"うさぎ", "ハチワレ", "ちいかわ"},
		outfit: "着せ替え", headwear: "頭のアクセサリー", eyewear: "目元のアクセサリー", facewear: "顔のアクセサリー", automatic: "自動", emptySlot: "なし",
		listen: "音楽を聴く", stopMusic: "音楽を聴くのをやめる",
	},
	"ko": {
		title: "데스크톱 펫", characters: "캐릭터", actions: "동작", language: "언어", scale: "크기", appearance: "메뉴 스타일",
		next: "다음 캐릭터로 바꾸기", greet: "인사하기", snack: "간식 주기", pause: "키보드와 마우스 반응 일시 중지",
		resume: "키보드와 마우스 반응 다시 켜기", inputUnavailable: "전역 입력을 사용할 수 없습니다",
		customScale: "크기 직접 입력…", reset: "오른쪽 아래로 옮기기", show: "펫 표시", hide: "펫 숨기기", credits: "리소스 출처", quit: "종료",
		warm: "따뜻한 색상", dark: "어두운 색상", system: "Windows 기본 스타일",
		scalePrompt: "크기를 %d%%에서 %d%% 사이로 입력하세요.", invalidScale: "표시된 범위 안의 정수를 입력하세요.", apply: "적용", cancel: "취소",
		resizeError: "펫 크기를 바꿀 수 없습니다", saveError: "설정을 저장할 수 없습니다", names: [3]string{"우사기", "하치와레", "치이카와"},
		outfit: "꾸미기", headwear: "머리 장식", eyewear: "눈 장식", facewear: "얼굴 장식", automatic: "자동", emptySlot: "착용 안 함",
		listen: "음악 듣기", stopMusic: "음악 듣기 중지",
	},
}

func (a *application) text() menuText {
	if text, ok := translations[a.preferences.Language]; ok {
		return text
	}
	return translations[defaultLanguage]
}

func (t menuText) characterName(character pet.Character) string {
	for i, choice := range pet.DesktopCharacters() {
		if choice == character {
			return t.names[i]
		}
	}
	return character.Name()
}
