package app

import (
	"strings"
	"testing"
	"time"

	"emis-desktop/internal/message"
)

func TestPlatformFilePurposeLabelAndCode(t *testing.T) {
	if got := platformFilePurposeLabel("SIGNATURE"); got != "签名文件" {
		t.Fatalf("分类中文名错误: %s", got)
	}
	if got := platformFilePurposeCode("知情同意书"); got != "CONSENT_DOCUMENT" {
		t.Fatalf("分类编码还原错误: %s", got)
	}
	if got := platformFilePurposeLabel("CUSTOM_X"); got != "CUSTOM_X" {
		t.Fatalf("未知分类应原样显示: %s", got)
	}
	options := platformFilePurposeOptions("CUSTOM_X", true)
	if options[0] != "全部" || options[len(options)-1] != "CUSTOM_X" {
		t.Fatalf("分类选项错误: %v", options)
	}
}

func TestMessageHelpersQueueSuccessAndError(t *testing.T) {
	a := New(&fakeAPI{}, &memorySecrets{}, &memoryPrefs{})
	now := time.Date(2026, 12, 21, 3, 0, 0, 0, time.UTC)
	a.now = func() time.Time { return now }
	a.messageSuccess("保存成功")
	a.messageError("保存失败")
	items := a.messages.Items(now)
	if len(items) != 2 || items[0].Kind != message.KindSuccess || items[1].Kind != message.KindError {
		t.Fatalf("消息队列错误: %#v", items)
	}
	if !strings.Contains(items[0].Text, "成功") {
		t.Fatalf("消息文案错误: %s", items[0].Text)
	}
}
