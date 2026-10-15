<script lang="ts">
	import SEO from '$lib/components/common/SEO.svelte';
	import JsonLD from '$lib/components/common/JsonLD.svelte';
	import { siteConfig } from '$lib/config';
	import { buildCollectionPageSchema } from '$lib/seo';

	let { data } = $props();

	const schema = buildCollectionPageSchema({
		title: '태그',
		description: '모든 태그 목록',
		url: `${siteConfig.url}/tags`
	});
</script>

<SEO title="태그" description="카테고리별로 태그와 글을 찾아보세요." canonicalUrl={`${siteConfig.url}/tags`} />
<JsonLD {schema} />

<section>
	<h1 class="text-2xl font-bold tracking-tight">태그</h1>
	<p class="mt-2 text-sm text-muted-foreground">카테고리를 선택하면 해당 글에 사용된 태그만 표시합니다.</p>
	<nav class="mt-6 flex flex-wrap gap-2" aria-label="태그 카테고리 필터">
		{#each ['', ...data.categories] as category}
			<a
				href={category ? `/tags?category=${encodeURIComponent(category)}` : '/tags'}
				aria-current={data.activeCategory === category ? 'page' : undefined}
				class="rounded-md px-3 py-2 text-sm font-medium transition-colors {data.activeCategory === category ? 'bg-primary text-primary-foreground' : 'bg-secondary text-secondary-foreground hover:bg-secondary/70'}"
			>{category || '전체'}</a>
		{/each}
	</nav>
	<p class="mt-5 text-sm text-muted-foreground" role="status">
		{data.activeCategory || '전체'} · 글 {data.postCount}개 · 태그 {data.tags.length}개
	</p>
	<div class="mt-4 flex flex-wrap gap-2" data-tag-list>
		{#each data.tags as { name, count }}
			<a
				href={`/tags/${encodeURIComponent(name)}${data.activeCategory ? `?category=${encodeURIComponent(data.activeCategory)}` : ''}`}
				class="rounded-md bg-secondary px-3 py-1.5 text-sm text-secondary-foreground transition-colors hover:bg-primary hover:text-primary-foreground"
			>
				{name}
				<span class="ml-1 text-xs opacity-60">{count}</span>
			</a>
		{/each}
	</div>
</section>
