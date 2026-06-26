import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
	plugins: [tailwindcss(), sveltekit()],
	server: {
		host: '0.0.0.0', // Important for Docker compatibility
		proxy: {
			'/api': {
				target: 'http://backend:8080',
				changeOrigin: true
			}
		}
	}
});
