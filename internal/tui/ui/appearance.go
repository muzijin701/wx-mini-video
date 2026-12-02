package ui

import "strings"

// AppearanceMode 是外观模式的用户选择：跟随系统、浅色或深色。
type AppearanceMode string

const (
	AppearanceSystem AppearanceMode = "system"
	AppearanceLight  AppearanceMode = "light"
	AppearanceDark   AppearanceMode = "dark"
)

// Valid 报告外观模式是否为可识别的值。
func (m AppearanceMode) Valid() bool {
	switch m {
	case AppearanceSystem, AppearanceLight, AppearanceDark:
		return true
	default:
		return false
	}
}

// ParseAppearance 将配置字符串解析为外观模式；无效值回退为跟随系统。
func ParseAppearance(raw string) AppearanceMode {
	mode := AppearanceMode(strings.TrimSpace(raw))
	if mode.Valid() {
		return mode
	}
	return AppearanceSystem
}

// DisplayName 返回面向用户的外观模式名称。
func (m AppearanceMode) DisplayName() string {
	switch m {
	case AppearanceLight:
		return "浅色"
	case AppearanceDark:
		return "深色"
	default:
		return "跟随系统"
	}
}

// NextAppearance 按 跟随系统 → 浅色 → 深色 → 跟随系统 循环。
func NextAppearance(mode AppearanceMode) AppearanceMode {
	switch mode {
	case AppearanceLight:
		return AppearanceDark
	case AppearanceDark:
		return AppearanceSystem
	default:
		return AppearanceLight
	}
}

// ResolveDark 把外观模式解析为实际的明暗状态；跟随系统时读取系统偏好。
func ResolveDark(mode AppearanceMode) bool {
	switch mode {
	case AppearanceLight:
		return false
	case AppearanceDark:
		return true
	default:
		return SystemDark()
	}
}
