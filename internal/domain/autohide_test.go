package domain

import "testing"

// TestNormalizeAutoHideEdge 验证边缘值规范化
func TestNormalizeAutoHideEdge(t *testing.T) {
	if NormalizeAutoHideEdge("left") != AutoHideEdgeLeft {
		t.Fatal("left should be kept")
	}
	if NormalizeAutoHideEdge("right") != AutoHideEdgeRight {
		t.Fatal("right should be kept")
	}
	if NormalizeAutoHideEdge("top") != AutoHideEdgeTop {
		t.Fatal("top should stay a known value even if unused")
	}
	if NormalizeAutoHideEdge("nope") != AutoHideEdgeAuto {
		t.Fatal("unknown edge should become auto")
	}
}

// TestClampAutoHideDelayMs 验证延迟范围
func TestClampAutoHideDelayMs(t *testing.T) {
	if ClampAutoHideDelayMs(0) != DefaultAutoHideDelayMs {
		t.Fatal("zero should use default")
	}
	if ClampAutoHideDelayMs(50) != MinAutoHideDelayMs {
		t.Fatal("below min should clamp")
	}
	if ClampAutoHideDelayMs(9000) != MaxAutoHideDelayMs {
		t.Fatal("above max should clamp")
	}
	if ClampAutoHideDelayMs(800) != 800 {
		t.Fatal("in-range delay should be kept")
	}
}
