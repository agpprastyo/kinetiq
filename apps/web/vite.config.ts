import adapterCloudflare from '@sveltejs/adapter-cloudflare';
import adapterNode from '@sveltejs/adapter-node';
import adapterStatic from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

const isCloudflare = process.env.ADAPTER === 'cloudflare' || process.env.CF_PAGES === '1';
const isNode = process.env.ADAPTER === 'node';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: isCloudflare
				? adapterCloudflare()
				: isNode
					? adapterNode()
					: adapterStatic({
							pages: 'build',
							assets: 'build',
							fallback: 'index.html'
						}),
			alias: {
				$lib: 'src/lib',
				'$lib/*': 'src/lib/*'
			}
		})
	]
});
