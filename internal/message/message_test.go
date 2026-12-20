package message

import (
	"testing"
	"time"
)

func TestQueuePushExpireAndDismiss(t *testing.T) {
	now := time.Date(2026, 12, 21, 3, 0, 0, 0, time.UTC)
	var q Queue
	okID := q.Success("保存成功", now)
	q.Error("保存失败", now)
	if okID == 0 || q.Len() != 2 {
		t.Fatalf("push failed: id=%d len=%d", okID, q.Len())
	}
	if got := q.Items(now.Add(2 * time.Second)); len(got) != 2 {
		t.Fatalf("items before expiry = %d", len(got))
	}
	// 成功 3 秒过期，错误 6 秒仍在。
	got := q.Items(now.Add(4 * time.Second))
	if len(got) != 1 || got[0].Kind != KindError {
		t.Fatalf("items after success expiry = %#v", got)
	}
	q.Dismiss(got[0].ID)
	if q.Len() != 0 {
		t.Fatalf("dismiss left %d items", q.Len())
	}
	if id := q.Info("  ", now); id != 0 || q.Len() != 0 {
		t.Fatalf("blank message accepted: id=%d len=%d", id, q.Len())
	}
}

func TestQueueCapsStackAndKeepsNewest(t *testing.T) {
	now := time.Now()
	var q Queue
	for i := 0; i < maxItems+3; i++ {
		q.Info("提示", now)
	}
	items := q.Items(now)
	if len(items) != maxItems || items[0].ID != 4 {
		t.Fatalf("cap failed: %#v", items)
	}
}
