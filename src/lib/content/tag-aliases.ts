const aliases: Record<string, string> = {
	agent: 'ai-agent',
	agents: 'ai-agent',
	postgres: 'postgresql',
	k8s: 'kubernetes',
	ent: 'entgo',
	msa: 'microservices',
	codegen: 'code-generation'
};

export function canonicalTag(tag: string): string {
	const normalized = tag.trim().toLowerCase();
	return Object.hasOwn(aliases, normalized) ? aliases[normalized] : normalized;
}
