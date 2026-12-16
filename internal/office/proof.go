package office

import (
	"fmt"
	"strings"
	"unicode"
)

const proofPrompt = `只找有把握的错别字。逐条复核，原文能成立就不要报。只允许单字误写、明显重复一个字、漏一个字或相邻两个字颠倒。
不检查语病、语气、用词偏好、标点、排版、繁简、大小写、事实和数字。不要改写同义词，保留人名、地名、机构、品牌、术语、缩写、代码和网址。
只输出 JSON 数组，例 [{"from":"再接再励","to":"再接再厉","kind":"错字","confidence":"high"}]。kind 只能是错字、重字、漏字、颠倒。只保留 high。每项只改一处，from 必须在原文中精确、唯一、单行出现，可带少量相同上下文。无误或不确定输出 []。`

type correction struct{ From, To, Kind, Confidence string }

// Separate the change from the matching context supplied for disambiguation.
func difference(from, to string) (left, a, b, right []rune) {
	a, b = []rune(from), []rune(to)
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	left = a[:i]
	a, b = a[i:], b[i:]
	n := 0
	for n < len(a) && n < len(b) && a[len(a)-1-n] == b[len(b)-1-n] {
		n++
	}
	return left, a[:len(a)-n], b[:len(b)-n], a[len(a)-n:]
}
func (x correction) certain() bool {
	if x.Confidence != "high" || len(x.From) > 256 || x.From == "" || len(x.To) > 256 || x.To == "" || strings.ContainsAny(x.From+x.To, "\t\r\n\x00") {
		return false
	}
	l, a, b, _ := difference(x.From, x.To)
	for _, part := range [][]rune{a, b} {
		for _, r := range part {
			if !unicode.IsLetter(r) {
				return false
			}
		}
	}
	switch x.Kind {
	case "错字":
		return len(a) == 1 && len(b) == 1 && !strings.EqualFold(string(a), string(b)) && unicode.Is(unicode.Han, a[0]) == unicode.Is(unicode.Han, b[0])
	case "漏字":
		return len(a) == 0 && len(b) == 1
	case "重字":
		return len(a) == 1 && len(b) == 0 && len(l) > 0 && l[len(l)-1] == a[0]
	case "颠倒":
		return len(a) == 2 && len(b) == 2 && a[0] == b[1] && a[1] == b[0]
	}
	return false
}
func (x correction) description() string {
	_, a, b, _ := difference(x.From, x.To)
	switch x.Kind {
	case "重字":
		return fmt.Sprintf("「%s」可能多写了一次", string(a))
	case "漏字":
		return fmt.Sprintf("可能漏了「%s」", string(b))
	case "颠倒":
		return fmt.Sprintf("「%s」的顺序可能颠倒了", string(a))
	default:
		return fmt.Sprintf("「%s」疑似错字，建议改为「%s」", string(a), string(b))
	}
}
func (x Issue) Location() string {
	if x.Page > 0 {
		return fmt.Sprintf("第 %d 页", x.Page)
	}
	if x.Paragraph > 0 {
		return fmt.Sprintf("第 %d 段", x.Paragraph)
	}
	return fmt.Sprintf("第 %d 行", x.Line)
}
func (x Issue) Change() string {
	l, a, b, r := difference(x.From, x.To)
	prefix, suffix := string(l[max(0, len(l)-3):]), string(r[:min(3, len(r))])
	return prefix + string(a) + suffix + " → " + prefix + string(b) + suffix
}
func (x Issue) Details() string {
	return x.Location() + "    " + x.Reason + "\n原文    " + x.Context + "\n建议    " + x.Suggestion
}
