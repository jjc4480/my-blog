import { redirect, json } from '@sveltejs/kit';
import { building, dev } from '$app/environment';
import { getSessionUser } from '$lib/server/session';
import type { Handle } from '@sveltejs/kit';

export const handle: Handle = async ({ event, resolve }) => {
	const { pathname } = event.url;
	const isProtected = pathname.startsWith('/drafts') || pathname.startsWith('/api/drafts');

	event.locals.user = null;

	// During `vite build` prerender, platform bindings are unavailable and
	// the Cloudflare adapter throws on any platform.env access. No user is
	// ever authenticated at build time, so skip the whole env-backed block.
	if (!building) {
		const { getEnv } = await import('$lib/server/env');
		const env = getEnv(event.platform);
		const secret = env.SESSION_SECRET;

		if (secret) {
			event.locals.user = await getSessionUser(event.cookies, secret);
		}

		if (!event.locals.user && dev) {
			event.locals.user = { login: env.ALLOWED_GITHUB_USER || 'dev', token: '' };
		}
	}

	if (isProtected && !event.locals.user) {
		if (pathname.startsWith('/api/')) {
			return json({ error: 'Unauthorized' }, { status: 401 });
		}
		redirect(302, '/auth/github');
	}

	if (isProtected && pathname.startsWith('/api/') && event.locals.user && !event.locals.user.token && !dev) {
		return json({ error: 'NoToken' }, { status: 401 });
	}

	const response = await resolve(event);

	response.headers.set('X-Content-Type-Options', 'nosniff');
	response.headers.set('X-Frame-Options', 'DENY');
	response.headers.set('Referrer-Policy', 'strict-origin-when-cross-origin');
	response.headers.set('Permissions-Policy', 'camera=(), microphone=(), geolocation=()');
	response.headers.set(
		'Content-Security-Policy',
		[
			"default-src 'self'",
			"script-src 'self' 'unsafe-inline' https://*.googlesyndication.com https://*.doubleclick.net https://*.adtrafficquality.google https://fundingchoicesmessages.google.com https://static.cloudflareinsights.com",
			"style-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net",
			"img-src 'self' data: https:",
			"font-src 'self' https://cdn.jsdelivr.net",
			"connect-src 'self' https://api.github.com https://*.googlesyndication.com https://*.doubleclick.net https://*.adtrafficquality.google https://fundingchoicesmessages.google.com https://www.google.com https://cloudflareinsights.com",
			"frame-src 'self' https://*.googlesyndication.com https://*.doubleclick.net https://*.adtrafficquality.google https://www.google.com https://fundingchoicesmessages.google.com",
			"frame-ancestors 'none'",
			"base-uri 'self'",
			"form-action 'self'"
		].join('; ')
	);

	return response;
};
