<script lang="ts">
	import { onMount } from 'svelte';

	let ad: HTMLModElement;

	onMount(() => {
		let initialized = false;
		const observer = new ResizeObserver(() => {
			if (initialized || !ad.isConnected || ad.getBoundingClientRect().width === 0) return;
			initialized = true;
			observer.disconnect();

			const adsWindow = window as Window & {
				adsbygoogle?: { push: (request: Record<string, never>) => unknown };
			};
			try {
				(adsWindow.adsbygoogle ??= [] as Record<string, never>[]).push({});
			} catch (error) {
				console.warn('Post-bottom ad initialization failed', error);
			}
		});
		observer.observe(ad);
		return () => observer.disconnect();
	});
</script>

<aside class="post-bottom-ad" aria-label="광고">
	<ins
		bind:this={ad}
		class="adsbygoogle"
		style="display:block"
		data-ad-client="ca-pub-1379351248109137"
		data-ad-slot="8802135586"
		data-ad-format="auto"
		data-full-width-responsive="true"
	></ins>
</aside>

<style>
	.post-bottom-ad {
		margin-block: 2.5rem;
		width: 100%;
		min-width: 0;
	}
</style>
