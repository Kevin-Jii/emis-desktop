package collapse

import "testing"

func TestMultipleAllowsManyOpen(t *testing.T) {
	g := NewGroup(ModeMultiple, true)
	if !g.IsOpen("a") || !g.IsOpen("b") {
		t.Fatal("默认展开时全部面板应展开")
	}
	g.Toggle("a")
	if g.IsOpen("a") || !g.IsOpen("b") {
		t.Fatal("多展开模式收起 a 不应影响 b")
	}
	g.Toggle("a")
	if !g.IsOpen("a") || !g.IsOpen("b") {
		t.Fatal("多展开模式应允许 a、b 同时展开")
	}
}

func TestAccordionKeepsOneOpen(t *testing.T) {
	g := NewGroup(ModeAccordion, true)
	g.SetOpen("a", true)
	if !g.IsOpen("a") || g.IsOpen("b") || g.IsOpen("c") {
		t.Fatal("手风琴模式展开 a 应收起默认展开的 b、c")
	}
	g.Toggle("b")
	if g.IsOpen("a") || !g.IsOpen("b") {
		t.Fatal("手风琴模式展开 b 应收起 a")
	}
	g.Toggle("b")
	if g.IsOpen("b") {
		t.Fatal("手风琴模式应允许收起当前面板")
	}
}

func TestExpandCollapseAllAndReset(t *testing.T) {
	g := NewGroup(ModeMultiple, false)
	if g.IsOpen("a") {
		t.Fatal("默认收起时面板应收起")
	}
	g.ExpandAll("a", "b", "c")
	if !g.IsOpen("a") || !g.IsOpen("b") || !g.IsOpen("c") {
		t.Fatal("ExpandAll 应展开全部")
	}
	g.CollapseAll("a", "c")
	if g.IsOpen("a") || !g.IsOpen("b") || g.IsOpen("c") {
		t.Fatal("CollapseAll 应只收起给定面板")
	}
	g.Reset()
	if g.IsOpen("b") {
		t.Fatal("Reset 应恢复默认收起")
	}

	accordion := NewGroup(ModeAccordion, false)
	accordion.ExpandAll("a", "b")
	if !accordion.IsOpen("a") || accordion.IsOpen("b") {
		t.Fatal("手风琴模式 ExpandAll 只展开第一个")
	}
}

func TestZeroValueGroup(t *testing.T) {
	var g Group
	if g.IsOpen("a") {
		t.Fatal("零值 Group 默认收起")
	}
	if !g.Toggle("a") || !g.IsOpen("a") {
		t.Fatal("零值 Group 应可直接使用")
	}
}
