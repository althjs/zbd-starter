/** 카드 메모 잠금 — 한 사람이 열면 남은 못 연다. 「실시간 공동 편집」 플러그인이 이 파일을 갈아 끼우면 마크다운 메모는 함께 연다 */
import type { Shape } from '#lib/shared/types/work.ts';

/** 이 메모를 지금 열 수 없으면 편집 중인 사람 이름, 열 수 있으면 '' */
export function shapeLockedBy(s: Shape, myName?: string): string {
	const who = s.activeEditorName || '';
	return who && who !== myName ? who : '';
}
