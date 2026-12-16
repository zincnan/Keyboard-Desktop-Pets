package main

import (
	"context"
	"strings"

	"desktop-pet/internal/office"
)

func (c officeSettings) configured() bool {
	return c.service().Validate() == nil
}
func (c officeSettings) service() office.Service {
	return office.Service{Endpoint: c.Endpoint, Model: c.Model, Protocol: c.Protocol, ExactURL: c.ExactURL}
}

func (a *application) serviceDialog() {
	a.configuringService = true
	a.model.ClearInput()
	defer func() { a.configuringService = false }()
	cfg := &a.preferences.Office
	key, e := protectKey(cfg.Secret, true)
	if e != nil {
		a.alert("无法读取此账户保存的密钥，请重新配置。")
	}
	mode := cfg.Protocol
	if mode == "" {
		mode = office.OpenAI
	}
	exact := cfg.ExactURL
	f := newForm("AI 服务配置", panelWidth, 258)
	f.line(0xffff, gutter, 10, 52, "接口格式")
	f.button(20, fieldX, 10, 146, "OpenAI 兼容")
	f.button(21, 220, 10, 146, "Anthropic 兼容")
	f.line(0xffff, gutter, 35, 52, "地址类型")
	f.button(22, fieldX, 35, 146, "基础地址 · 自动补全")
	f.button(23, 220, 35, 146, "完整地址 · 原样使用")
	f.field(10, 60, "服务地址", cfg.Endpoint, 0)
	f.edit(30, fieldX, 82, fieldWidth, 30, "", 0x200844)
	f.field(11, 118, "模型名称", cfg.Model, 0)
	f.line(31, fieldX, 138, fieldWidth, "")
	f.field(12, 160, "API Key", string(key), 0x20)
	f.line(0xffff, fieldX, 180, fieldWidth, "可留空。密钥由 Windows 当前用户加密保存。")
	f.note(32, gutter, 202, innerWidth, 22, "")
	f.button(13, gutter, 227, buttonW, "清除配置")
	f.button(14, 90, 227, buttonW, "测试连接")
	f.footer(227, "保存", a.text().cancel)

	var pending chan error
	var cancel context.CancelFunc
	reset := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		pending = nil
		f.enable(14, true)
		f.set(14, "测试连接")
	}
	defer func() {
		if cancel != nil {
			cancel()
		}
	}()
	service := func() office.Service {
		return office.Service{Protocol: mode, ExactURL: exact, Endpoint: strings.TrimSpace(f.get(10)), Model: strings.TrimSpace(f.get(11)), Key: strings.TrimSpace(f.get(12))}
	}
	refresh := func() {
		reset()
		s := service()
		address, err := s.URL()
		tip := "测试只发送 ping。每次处理文档前都会征求同意。"
		if err != nil {
			address = err.Error()
			if s.Endpoint == "" {
				address = "可填局域网地址。厂商提供完整 POST 路径时选「完整地址」。"
			}
		} else if strings.HasPrefix(address, "http://") {
			tip = "HTTP 明文传输，请只在可信局域网内使用。测试只发送 ping。"
		}
		f.set(30, address)
		f.set(32, tip)
	}
	protocol := func() {
		id := uintptr(20)
		endpoint, model := "https://api.openai.com", "例如 gpt-4.1-mini 或 qwen4-35b-a3b"
		if mode == office.Anthropic {
			id = 21
			endpoint = "https://api.anthropic.com"
			model = "例如 claude-sonnet-4-5，或服务端的模型 ID"
		}
		f.selectMode(id, map[uintptr]string{20: "OpenAI 兼容", 21: "Anthropic 兼容"})
		route := uintptr(22)
		if exact {
			route = 23
			endpoint = "https://example.com/custom/inference"
		}
		f.selectMode(route, map[uintptr]string{22: "基础地址 · 自动补全", 23: "完整地址 · 原样使用"})
		f.cue(10, endpoint)
		f.cue(11, "输入服务端提供的模型 ID")
		f.cue(12, "需要鉴权时填写")
		f.set(31, model)
		refresh()
	}
	f.init = protocol
	f.tick = func() {
		select {
		case err := <-pending:
			reset()
			if err != nil {
				f.set(32, "连接失败 · "+compactName(err.Error(), 69))
			} else {
				f.set(32, "连接成功 · 模型已返回有效文本。点击保存即可使用。")
			}
		default:
		}
	}
	f.command = func(id, event uintptr) bool {
		switch id {
		case 20, 21:
			mode = office.OpenAI
			if id == 21 {
				mode = office.Anthropic
			}
			protocol()
		case 22, 23:
			exact = id == 23
			protocol()
		case 10, 11, 12:
			if event == 0x300 {
				refresh()
			}
		case 13:
			for i := uintptr(10); i <= 12; i++ {
				f.set(i, "")
			}
			refresh()
			f.set(32, "保存后清除配置，所有 AI 功能将停用。")
		case 14, 1:
			s := service()
			if id == 1 && s.Endpoint == "" && s.Model == "" && s.Key == "" {
				cfg.ExactURL = false
				cfg.Endpoint, cfg.Model, cfg.Protocol, cfg.Secret = "", "", "", nil
				return false
			}
			if err := s.Validate(); err != nil {
				f.set(32, err.Error())
				return true
			}

			if id == 14 {
				reset()
				ctx, stop := context.WithCancel(context.Background())
				cancel = stop
				ch := make(chan error, 1)
				pending = ch
				f.set(32, "正在测试模型，请稍候…")
				f.set(14, "测试中…")
				f.enable(14, false)
				go func() { ch <- s.Test(ctx) }()
				return true
			}
			secret, err := protectKey([]byte(s.Key), false)
			if err != nil {
				f.set(32, err.Error())
				return true
			}
			cfg.ExactURL = exact
			cfg.Endpoint, cfg.Model, cfg.Secret, cfg.Protocol = s.Endpoint, s.Model, secret, s.Protocol
			return false
		}
		return true
	}
	if f.show(a) {
		a.save()
	}
}
