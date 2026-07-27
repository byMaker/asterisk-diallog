<script lang="ts">
	let { rows = 10, showTechDetails = false, allowDelete = false } = $props<{
		rows?: number;
		showTechDetails?: boolean;
		allowDelete?: boolean;
	}>();
</script>

{#each Array(rows) as _, i}
	<tr class="table-row">
		<td class="table-td sticky left-0 z-10 !border-r-0 shadow-[inset_-1px_0_0_0_#e2e8f0] dark:shadow-[inset_-1px_0_0_0_#27272a] bg-white dark:bg-[#18181b]">
			<div class="h-4 w-24 bg-slate-200 dark:bg-slate-700 rounded animate-pulse mb-1"></div>
			<div class="h-3 w-16 bg-slate-100 dark:bg-slate-800 rounded animate-pulse"></div>
		</td>
		<td class="table-td hidden sm:table-cell w-20 text-center">
			<div class="flex justify-center items-center w-full">
				<div class="w-4 h-4 rounded-full bg-slate-200 dark:bg-slate-700 animate-pulse"></div>
			</div>
		</td>
		<td class="table-td">
			<div class="h-4 w-28 bg-slate-200 dark:bg-slate-700 rounded animate-pulse mb-1"></div>
			<div class="h-3 w-20 bg-slate-100 dark:bg-slate-800 rounded animate-pulse"></div>
		</td>
		<td class="table-td">
			<div class="h-4 w-24 bg-slate-200 dark:bg-slate-700 rounded animate-pulse"></div>
		</td>
		<td class="table-td hidden xl:table-cell">
			<div class="h-4 w-20 bg-slate-200 dark:bg-slate-700 rounded animate-pulse"></div>
		</td>
		<td class="table-td hidden lg:table-cell">
			<div class="h-4 w-12 bg-slate-200 dark:bg-slate-700 rounded animate-pulse"></div>
		</td>
		<td class="table-td">
			<div class="h-4 w-12 bg-slate-200 dark:bg-slate-700 rounded animate-pulse"></div>
		</td>
		<td class="table-td hidden lg:table-cell">
			<div class="h-4 w-16 bg-slate-200 dark:bg-slate-700 rounded animate-pulse"></div>
		</td>
		<td class="table-td hidden xl:table-cell">
			<div class="h-4 w-24 bg-slate-200 dark:bg-slate-700 rounded animate-pulse"></div>
		</td>
		<td class="table-td hidden xl:table-cell">
			<div class="h-4 w-24 bg-slate-200 dark:bg-slate-700 rounded animate-pulse"></div>
		</td>
		<td class="table-td hidden xl:table-cell">
			<div class="h-4 w-24 bg-slate-200 dark:bg-slate-700 rounded animate-pulse"></div>
		</td>
		<td class="table-td">
			<div class="flex justify-center">
				<div class="w-8 h-8 rounded-lg bg-slate-200 dark:bg-slate-700 animate-pulse"></div>
			</div>
		</td>
		{#if showTechDetails}
			<td class="table-td text-center">
				<div class="flex justify-center">
					<div class="w-8 h-8 rounded-lg bg-slate-200 dark:bg-slate-700 animate-pulse"></div>
				</div>
			</td>
		{/if}
		<td class="table-td">
			<div class="flex justify-center">
				<div class="w-8 h-8 rounded-lg bg-slate-200 dark:bg-slate-700 animate-pulse"></div>
			</div>
		</td>
		{#if allowDelete}
			<td class="table-td text-center">
				<div class="flex justify-center">
					<div class="w-8 h-8 rounded-lg bg-slate-200 dark:bg-slate-700 animate-pulse"></div>
				</div>
			</td>
		{/if}
	</tr>
{/each}
