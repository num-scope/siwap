package domain

const (
	AutoHideEdgeAuto  = "auto"
	AutoHideEdgeLeft  = "left"
	AutoHideEdgeRight = "right"
	AutoHideEdgeTop   = "top"

	MinAutoHideDelayMs           = 200
	MaxAutoHideDelayMs           = 5000
	DefaultAutoHideDelayMs       = 800
	DefaultAutoHideRevealDelayMs = 1000
)

// NormalizeAutoHideEdge 将自动隐藏边缘规范化为 auto/left/right/top
func NormalizeAutoHideEdge(value string) string {
	switch value {
	case AutoHideEdgeLeft, AutoHideEdgeRight, AutoHideEdgeTop:
		return value
	default:
		return AutoHideEdgeAuto
	}
}

// ClampAutoHideDelayMs 将自动隐藏延迟限制在可用范围内
func ClampAutoHideDelayMs(value int) int {
	if value <= 0 {
		return DefaultAutoHideDelayMs
	}
	if value < MinAutoHideDelayMs {
		return MinAutoHideDelayMs
	}
	if value > MaxAutoHideDelayMs {
		return MaxAutoHideDelayMs
	}
	return value
}
