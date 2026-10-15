import { getCategories, getTags } from '$lib/content/posts';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async ({ parent, url }) => {
	const { allPosts } = await parent();
	const categories = getCategories(allPosts);
	const requestedCategory = url.searchParams.get('category') ?? '';
	const activeCategory = categories.includes(requestedCategory) ? requestedCategory : '';
	const posts = activeCategory ? allPosts.filter((p) => p.category === activeCategory) : allPosts;
	const tags = getTags(posts).map((name) => ({
		name,
		count: posts.filter((p) => p.tags.includes(name)).length
	}));

	return { tags, categories, activeCategory, postCount: posts.length };
};
