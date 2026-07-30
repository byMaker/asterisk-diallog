/// <reference types="node" />
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, loadEnv } from 'vite';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig(({ mode }) => {
	const env = loadEnv(mode, process.cwd() + '/..', '');
	const appPort = env.HOST_APP_PORT || '8080';

	return {
		plugins: [tailwindcss(), sveltekit()],
		server: {
			host: '0.0.0.0', // Important for Docker compatibility
			proxy: {
				'/api': {
					target: `http://backend:${appPort}`,
					changeOrigin: true
				}
			}
		}
	};
});
