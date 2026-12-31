<script lang="ts">
	/** 「최근 로그인」 표시 — 감싼 단추(position: relative)의 오른쪽 위에, under 면 아래 가운데(동그란 소셜 단추) */
	import { getLastLogin, type LoginRealm } from './last-login.ts';

	let { realm, method, under = false }: { realm: LoginRealm; method: string; under?: boolean } = $props();
	const on = $derived(getLastLogin(realm) == method);
</script>

{#if on}<span class="last" class:under>최근 로그인</span>{/if}

<style>
	.last {
		position: absolute;
		top: -9px;
		right: 12px;
		z-index: 1;
		padding: 3px 8px;
		border-radius: 999px;
		background: #d9483d;
		color: #fff;
		font-size: 11px;
		font-weight: 700;
		line-height: 1.3;
		white-space: nowrap;
		pointer-events: none;
	}
	.last.under {
		top: calc(100% + 7px);
		right: auto;
		left: 50%;
		transform: translateX(-50%);
	}
	.last.under::before {
		content: '';
		position: absolute;
		top: -4px;
		left: 50%;
		margin-left: -4px;
		border: solid transparent;
		border-width: 0 4px 5px;
		border-bottom-color: #d9483d;
	}
</style>
