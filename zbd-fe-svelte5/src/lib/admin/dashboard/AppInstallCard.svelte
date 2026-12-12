<script lang="ts">
	/**
	 * 대시보드 「웹앱 설치」 바로가기(2026-10-16 대표) — 이 사이트에 있는 설치 앱 중 아직 안 깐 것만.
	 *  · 관리자 앱: 브라우저가 지금 주소에서 설치 신호(beforeinstallprompt — 설치 앱 플러그인이 app.html 에서 먼저 받아 둔다)를 줄 때 → 바로 설치 창
	 *  · 단독 앱(메신저 chat. · 웹메일 mail. · 웹오피스 office. · 포토샵 photo.): 그 주소가 관리자 주소 목록에 있고 내 메뉴에 그 화면이 있을 때
	 *    → 새 창 `?install=1`(설치 창은 그 주소에서만 뜬다 — 그 앱이 설치 안내를 연다)
	 * 이미 설치한 앱은 숨긴다 — 앱이 설치 창으로 열릴 때 남기는 표시(app-installed.ts). 다 깔았거나 설치할 것이 없으면 카드 자체가 없다.
	 * 아이콘 = 그 앱의 설치 정보(manifest — 「PWA 설정」 에서 등록한 아이콘)의 첫 아이콘. 못 읽거나 그림이 깨지면 기본 그림.
	 */
	import { ADMIN_APP_NAME, SINGLE_APP, SINGLE_APPS } from '../config.ts';
	import { HOSTING_ID } from '#lib/shared/config.ts';
	import { checkAuth } from '../profile.svelte.ts';
	import { installedApps, isStandalone, markInstalled } from '../app-installed.ts';
	import Icon from '../ui/Icon.svelte';

	type Item = { key: string; name: string; desc: string; icon: string; color: string; run: () => void };
	const APPS: Record<string, { desc: string; icon: string; color: string }> = {
		admin: { desc: '관리자 화면을 앱으로', icon: 'admin_panel_settings', color: '#173b37' },
		messenger: { desc: '메뉴 없이 메신저만', icon: 'forum', color: '#31726c' },
		mail: { desc: '메뉴 없이 웹메일만', icon: 'mail', color: '#2f5d8a' },
		office: { desc: '문서·시트·슬라이드', icon: 'description', color: '#5b4bc4' },
		photo: { desc: '사진 편집', icon: 'photo_filter', color: '#1b3a6b' }
	};

	// 설치 정보의 manifest 앱 키(관리자 앱은 없음)
	const MANIFEST_APP: Record<string, string> = { admin: '', messenger: 'messenger', mail: 'mail', office: 'office', photo: 'photo' };
	let icons = $state<Record<string, string>>({});
	let broken = $state<Record<string, boolean>>({});
	const asked = new Set<string>(); // 한 번만 묻는다(상태가 아니라 효과가 다시 돌지 않게)
	function pickIcon(list: any): string {
		if (!Array.isArray(list)) return '';
		const ok = list.filter((i) => i?.src && i.purpose != 'maskable');
		const near = ok.find((i) => String(i.sizes || '').includes('192')) || ok[0] || list.find((i) => i?.src);
		return near?.src ? String(near.src) : '';
	}
	async function loadIcon(key: string) {
		if (asked.has(key)) return;
		asked.add(key);
		try {
			const app = MANIFEST_APP[key];
			const r = await fetch(`/service/pwa/manifest?admin=1&${app ? 'app=' + app + '&' : ''}hostingId=${encodeURIComponent(HOSTING_ID)}`, { credentials: 'same-origin' });
			if (!r.ok) return;
			const src = pickIcon((await r.json())?.icons);
			if (src) icons[key] = new URL(src, location.href).href;
		} catch {
			/* 기본 그림 */
		}
	}

	// 안드로이드 브라우저 — 웹앱 / 즈비드 앱(구글 플레이, 업체 자동 연결·이 앱이 기본 앱) 중 고르게 한다
	const ANDROID = typeof navigator != 'undefined' && /Android/i.test(navigator.userAgent || '') && !isStandalone();
	let pick = $state<{ name: string; url: string; native: string } | null>(null);
	function nativeUrl(host: string, app: string) {
		const play = `https://play.google.com/store/apps/details?id=kr.zbd.android&referrer=${encodeURIComponent(`host=${host}&app=${app}`)}`;
		return `intent://connect?host=${encodeURIComponent(host)}&app=${app}#Intent;scheme=zbdchat;package=kr.zbd.android;S.browser_fallback_url=${encodeURIComponent(play)};end`;
	}
	let prompt = $state<any>(typeof window != 'undefined' ? (window as any).__zbdInstallPrompt || null : null);
	let installed = $state(installedApps());
	$effect(() => {
		const ready = () => (prompt = (window as any).__zbdInstallPrompt || null);
		const done = () => {
			prompt = null;
			installed = installedApps();
		};
		addEventListener('zbd:installable', ready);
		addEventListener('zbd:installed', done);
		addEventListener('focus', done);
		return () => {
			removeEventListener('zbd:installable', ready);
			removeEventListener('zbd:installed', done);
			removeEventListener('focus', done);
		};
	});

	const items = $derived.by(() => {
		const out: Item[] = [];
		if (!SINGLE_APP && !isStandalone() && prompt && !installed.includes('admin'))
			out.push({
				key: 'admin',
				name: ADMIN_APP_NAME,
				...APPS.admin,
				run: async () => {
					const e = prompt;
					prompt = null;
					e.prompt();
					const r = await e.userChoice.catch(() => null);
					if (r?.outcome == 'accepted') {
						markInstalled('admin');
						installed = installedApps();
					}
				}
			});
		for (const a of Object.values(SINGLE_APPS)) {
			if (!a.host || !a.url || installed.includes(a.key) || SINGLE_APP?.key == a.key || !checkAuth(a.home)) continue;
			const web = a.url + '?install=1';
			const app = a.key == 'messenger' ? 'chat' : a.key;
			out.push({ key: a.key, name: a.name, ...APPS[a.key], run: () => (ANDROID ? (pick = { name: a.name, url: web, native: nativeUrl(a.host, app) }) : window.open(web, '_blank')) });
		}
		return out;
	});
	$effect(() => {
		for (const it of items) loadIcon(it.key);
	});
</script>

{#if pick}
	<div class="dash-pick-bg" role="presentation" onclick={() => (pick = null)}>
		<div class="dash-pick" role="dialog" aria-modal="true" tabindex="-1" onclick={(e) => e.stopPropagation()} onkeydown={(e) => e.key == 'Escape' && (pick = null)}>
			<h6>{pick.name} 설치 방법</h6>
			<a class="dash-pick-btn main" href={pick.native} onclick={() => (pick = null)}>즈비드 앱으로 설치 (구글 플레이)</a>
			<small>이미 깔려 있으면 바로 이 사이트에 연결하고, 없으면 플레이스토어로 가요. 설치 뒤 자동으로 연결돼요.</small>
			<button
				type="button"
				class="dash-pick-btn"
				onclick={() => {
					window.open(pick?.url, '_blank');
					pick = null;
				}}>웹앱으로 설치</button
			>
			<small>스토어 없이 브라우저에서 바로 홈 화면에 추가해요.</small>
			<button type="button" class="dash-pick-x" onclick={() => (pick = null)}>닫기</button>
		</div>
	</div>
{/if}

{#if items.length}
	<section class="dash-apps">
		<header>
			<h6>웹앱 설치</h6>
			<span>홈 화면·작업 표시줄에서 바로 열어요</span>
		</header>
		<div class="dash-apps-list">
			{#each items as it (it.key)}
				<button type="button" class="dash-app" onclick={it.run}>
					{#if icons[it.key] && !broken[it.key]}
						<img class="dash-app-ic dash-app-img" src={icons[it.key]} alt="" onerror={() => (broken[it.key] = true)} />
					{:else}
						<span class="dash-app-ic" style:background={it.color}><Icon name={it.icon} sx={{ fontSize: 22, color: '#fff' }} /></span>
					{/if}
					<span class="dash-app-tx"><b>{it.name}</b><small>{it.desc}</small></span>
					<Icon name="download" sx={{ fontSize: 20, color: 'var(--zc-888, #888)' }} />
				</button>
			{/each}
		</div>
	</section>
{/if}

<style>
	.dash-pick-bg {
		position: fixed;
		inset: 0;
		z-index: 1500;
		background: rgba(0, 0, 0, 0.45);
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 16px;
	}
	.dash-pick {
		background: var(--zc-fff, #fff);
		border-radius: 14px;
		padding: 20px;
		width: 100%;
		max-width: 360px;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.dash-pick h6 {
		margin: 0 0 4px;
		font-size: 17px;
		font-weight: 700;
	}
	.dash-pick small {
		font-size: 12px;
		color: var(--zc-888, #888);
		margin-top: -4px;
	}
	.dash-pick-btn {
		display: block;
		text-align: center;
		padding: 12px;
		border-radius: 10px;
		border: 1px solid var(--zc-eee, #ddd);
		background: none;
		color: inherit;
		font: inherit;
		font-weight: 600;
		text-decoration: none;
		cursor: pointer;
	}
	.dash-pick-btn.main {
		background: #31726c;
		border-color: #31726c;
		color: #fff;
	}
	.dash-pick-x {
		align-self: flex-end;
		background: none;
		border: 0;
		color: inherit;
		font: inherit;
		cursor: pointer;
		padding: 6px 4px;
	}

	.dash-apps {
		background: var(--zc-fff, #fff);
		border-radius: 14px;
		box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
		padding: 16px 20px;
	}
	.dash-apps header {
		display: flex;
		align-items: baseline;
		gap: 10px;
		margin-bottom: 10px;
	}
	.dash-apps h6 {
		margin: 0;
		font-size: 15px;
		font-weight: 600;
	}
	.dash-apps header span {
		font-size: 12px;
		color: var(--zc-888, #888);
	}
	.dash-apps-list {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
		gap: 10px;
	}
	.dash-app {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 10px 12px;
		border: 1px solid var(--zc-eee, #eee);
		border-radius: 12px;
		background: none;
		color: inherit;
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.dash-app:hover {
		background: var(--zc-f8f9fa, #f8f9fa);
	}
	.dash-app-ic {
		width: 38px;
		height: 38px;
		border-radius: 10px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		flex: none;
	}
	.dash-app-img {
		object-fit: cover;
		display: block;
	}
	.dash-app-tx {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	.dash-app-tx small {
		font-size: 12px;
		color: var(--zc-888, #888);
	}
</style>
