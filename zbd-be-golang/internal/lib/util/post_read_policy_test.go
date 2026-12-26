package util

import "testing"

// 정책: 비공개 글·내부 기록은 관리자·글쓴이만(2026-12-26 — /user/post 가 로그인 없이 관리자 글 전부를 내줬다)
func TestPostReadablePolicy(t *testing.T) {
	cases := []struct {
		name         string
		group        string
		status       float64
		admin, owner bool
		want         bool
	}{
		{"공개 공지는 누구나", "NOTICE", 0, false, false, true},
		{"비공개(1)", "BLOG", 1, false, false, false},
		{"내부용(99)", "BLOG", 99, false, false, false},
		{"지움(-1)", "FREE", -1, false, false, false},
		{"내 비공개 글", "INQUIRY", 99, false, true, true},
		{"관리자는 비공개도", "BLOG", 99, true, false, true},
		{"웹오피스는 status 0 이어도 막음", "OFFICE", 0, false, false, false},
		{"소문자로 물어도 막음", "office", 0, false, false, false},
		{"라이프", "LIFE", 0, false, false, false},
		{"내 라이프", "LIFE", 0, false, true, true},
		{"AI 대화", "AI_CHAT", 0, false, false, false},
		{"관리자는 웹오피스", "OFFICE", 0, true, false, true},
	}
	for _, c := range cases {
		if got := PostReadable(c.group, c.status, c.admin, c.owner); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
