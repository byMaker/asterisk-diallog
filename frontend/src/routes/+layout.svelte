<script lang="ts">
	import "../app.css";
	import "@fontsource/poppins/400.css";
	import "@fontsource/poppins/500.css";
	import "@fontsource/poppins/600.css";
	import "@fontsource/poppins/700.css";
	import favicon from "$lib/assets/favicon.svg";
	import Toast from '$lib/components/Toast.svelte';
	import { onMount } from "svelte";
	import { initI18n } from '$lib/stores/i18n.svelte';

	let { children } = $props();

	onMount(() => {
		initI18n();

		const mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
		const handleChange = (e: MediaQueryListEvent) => {
			if (!("theme" in localStorage)) {
				if (e.matches) {
					document.documentElement.classList.add("dark");
				} else {
					document.documentElement.classList.remove("dark");
				}
			}
		};
		mediaQuery.addEventListener("change", handleChange);
		return () => mediaQuery.removeEventListener("change", handleChange);
	});
</script>

<svelte:head>
	<title>Asterisk DialLog</title>
	<link rel="icon" href={favicon} />
</svelte:head>
<div class="page-wrapper">
	{@render children()}
</div>
<Toast />
