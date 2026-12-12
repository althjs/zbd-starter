/**
 * 이 기기에 마이크·카메라가 있는지 미리 안다(2026-12-09 대표 — 없는 곳은 음성·영상 통화·음성 대화·받아쓰기를 숨김).
 * enumerateDevices() 는 권한 없이도 장치 종류(audioinput/videoinput)는 알려 준다(이름만 비어 있음).
 * 알 수 없을 때(API 없음·오류·아직 확인 전)는 있다고 보고 숨기지 않는다 — 있는데 숨기는 쪽이 더 나쁘다.
 */
export const media = $state({ mic: true, cam: true, checked: false });

async function check() {
	try {
		const md = typeof navigator == 'undefined' ? undefined : navigator.mediaDevices;
		if (!md?.enumerateDevices) return;
		const list = await md.enumerateDevices();
		media.mic = list.some((d) => d.kind == 'audioinput');
		media.cam = list.some((d) => d.kind == 'videoinput');
		media.checked = true;
	} catch {
		/* 모르면 그대로 둔다 */
	}
}

if (typeof navigator != 'undefined' && navigator.mediaDevices) {
	check();
	navigator.mediaDevices.addEventListener?.('devicechange', check);
}
