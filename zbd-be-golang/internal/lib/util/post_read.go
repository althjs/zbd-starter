package util

import "strings"

// privatePostGroups — posts 표를 쓰지만 게시판이 아닌 개인·내부 기록. 관리자·글쓴이가 아니면 어떤 조회 길로도 내보내지 않는다.
// (웹오피스는 자기 API·공유 링크로만, 라이프·AI 대화는 주인만)
var privatePostGroups = map[string]bool{"OFFICE": true, "LIFE": true, "AI_CHAT": true, "WIDGET_DATA": true}

// PostReadable — 글 읽기 판정 한 곳. 관리자·글쓴이는 늘, 나머지는 「공개(status 0) + 개인 기록이 아닌 것」 만.
func PostReadable(groupKey string, status float64, isAdmin, isOwner bool) bool {
	if isAdmin || isOwner {
		return true
	}
	return status == 0 && !privatePostGroups[strings.ToUpper(strings.TrimSpace(groupKey))]
}
