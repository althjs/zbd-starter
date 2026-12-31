/** 이 브라우저에서 마지막으로 성공한 로그인 방법(로그인 화면의 「최근 로그인」 표시, 2027-01-01). 서버에는 남기지 않는다. 소셜 회원 로그인은 콜백 화면이 적는다(Go core/social.go sessionScript) */
import { SK } from '../storage-keys.ts';

export type LoginMethod = 'EMAIL' | 'PASSKEY' | 'KAKAO' | 'NAVER' | 'GOOGLE';
export type LoginRealm = 'admin' | 'user';

export function getLastLogin(realm: LoginRealm) {
	try {
		return localStorage.getItem(SK.auth.lastLogin(realm)) || '';
	} catch {
		return '';
	}
}
export function setLastLogin(realm: LoginRealm, how: string) {
	try {
		localStorage.setItem(SK.auth.lastLogin(realm), how);
	} catch {}
}
