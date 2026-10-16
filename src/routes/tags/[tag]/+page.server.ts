import { redirect } from '@sveltejs/kit';
import { canonicalTag } from '$lib/content/tag-aliases';
import { getCategories } from '$lib/content/posts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ params, parent, url }) => {
	const tag = canonicalTag(params.tag);
	if (tag !== params.tag) {
		redirect(308, `/tags/${encodeURIComponent(tag)}${url.search}`);
	}
	const { allPosts } = await parent();
	const requestedCategory = url.searchParams.get('category') ?? '';
	const activeCategory = getCategories(allPosts).includes(requestedCategory) ? requestedCategory : '';
	const filtered = allPosts.filter((p) => p.tags.includes(params.tag) && (!activeCategory || p.category === activeCategory));

	const freq = new Map<string, number>();
	for (const post of filtered) {
		for (const t of post.tags) {
			if (t === params.tag) continue;
			freq.set(t, (freq.get(t) ?? 0) + 1);
		}
	}
	const relatedTags = [...freq.entries()]
		.sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
		.slice(0, 8)
		.map(([name, count]) => ({ name, count }));

	return {
		tag: params.tag,
		activeCategory,
		posts: filtered,
		relatedTags
	};
};
