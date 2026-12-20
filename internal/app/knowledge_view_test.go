package app

import (
	"testing"

	"emis-desktop/internal/api"
)

func TestKnowledgeBaseFilteredTreeKeepsAncestors(t *testing.T) {
	nodes := []api.KnowledgeBaseNode{
		{ID: 1, Code: "BASE", Name: "基础项", ValueType: "text", OrderNum: 1},
		{ID: 2, ParentID: 1, Code: "TEMP", Name: "体温", ValueType: "number", OrderNum: 1},
		{ID: 3, ParentID: 1, Code: "BP", Name: "血压", ValueType: "number", OrderNum: 2},
		{ID: 4, Code: "PAIN", Name: "疼痛评估", ValueType: "single", OrderNum: 2},
	}
	// 搜索命中子节点时保留祖先链，且忽略折叠状态。
	got := knowledgeBaseFilteredTree(nodes, map[int64]bool{1: true}, "体温")
	if len(got) != 2 || got[0].Node.ID != 1 || got[1].Node.ID != 2 || got[1].Depth != 1 {
		t.Fatalf("搜索应保留祖先链: %#v", got)
	}
	// 按编码搜索大小写不敏感。
	got = knowledgeBaseFilteredTree(nodes, nil, "pain")
	if len(got) != 1 || got[0].Node.ID != 4 {
		t.Fatalf("按编码搜索错误: %#v", got)
	}
	// 无关键词时按折叠状态展示。
	got = knowledgeBaseFilteredTree(nodes, map[int64]bool{1: true}, "  ")
	if len(got) != 2 || got[0].Node.ID != 1 || got[1].Node.ID != 4 {
		t.Fatalf("折叠展示错误: %#v", got)
	}
	if collapsed := knowledgeBaseCollapseAll(nodes); len(collapsed) != 1 || !collapsed[1] {
		t.Fatalf("全部收起应只收起有子节点的节点: %#v", collapsed)
	}
	if count := knowledgeBaseChildCount(nodes, 1); count != 2 {
		t.Fatalf("子节点计数错误: %d", count)
	}
}
