<script lang="ts">
	import { t } from '$lib/stores/i18n.svelte';
	import Tooltip from '$lib/components/Tooltip.svelte';
	import TableSkeleton from './TableSkeleton.svelte';
	import InfoPopover from '$lib/components/InfoPopover.svelte';
	import CommentPopover from '$lib/components/CommentPopover.svelte';
	import type { CallRecord } from '$lib/types';

	let {
		calls = [],
		loading = false,
		sortBy = '',
		sortDir = 'desc',
		showTechDetails = false,
		allowDelete = false,
		activeAudioCall = null,
		globalAudioPlaying = false,
		handleSort,
		formatDateTime,
		formatCallerId,
		formatTime,
		formatChannel,
		deleteCall,
		playAudio,
		addComment
	} = $props<{
		calls: CallRecord[];
		loading: boolean;
		sortBy: string;
		sortDir: 'asc' | 'desc';
		showTechDetails: boolean;
		allowDelete: boolean;
		activeAudioCall: any;
		globalAudioPlaying: boolean;
		handleSort: (column: string) => void;
		formatDateTime: (ds: string) => { date: string, time: string };
		formatCallerId: (clid: string, src: string) => string;
		formatTime: (seconds: number) => string;
		formatChannel: (channel: string) => string;
		deleteCall: (call: CallRecord) => void;
		playAudio: (call: CallRecord) => void;
		addComment: (call: CallRecord) => void;
	}>();
</script>

<div class="table-container lg:min-h-0 lg:overflow-y-auto">
	<table class="table-base">
		{#snippet sortIcon(column: string)}
			{#if sortBy !== column}
				<svg class="w-3.5 h-3.5 text-slate-300 dark:text-slate-600 shrink-0 transition-colors group-hover:text-slate-400" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" viewBox="0 0 24 24"><path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/></svg>
			{:else if sortDir === 'asc'}
				<svg class="w-3.5 h-3.5 text-teal-500 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M5 15l7-7 7 7"/></svg>
			{:else}
				<svg class="w-3.5 h-3.5 text-teal-500 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M19 9l-7 7-7-7"/></svg>
			{/if}
		{/snippet}
		<thead>
			<tr>
				<th class="table-th sticky left-0 z-20 lg:z-30 !border-r-0 shadow-[inset_-1px_0_0_0_#e2e8f0] dark:shadow-[inset_-1px_0_0_0_#374151] w-[110px]">
					<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('calldate')}>
						{t('date')}
						{@render sortIcon('calldate')}
					</button>
				</th>
				<th class="table-th hidden sm:table-cell w-20 text-center">
					<button class="flex items-center justify-center w-full gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('disposition')}>
						{t('dispos')}
						{@render sortIcon('disposition')}
					</button>
				</th>
				<th class="table-th">
					<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('src')}>
						{t('source')}
						{@render sortIcon('src')}
					</button>
				</th>
				<th class="table-th">
					<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('dst')}>
						{t('destination')}
						{@render sortIcon('dst')}
					</button>
				</th>
				<th class="table-th hidden xl:table-cell">
					<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('dcontext')}>
						{t('colContext')}
						{@render sortIcon('dcontext')}
					</button>
				</th>
				<th class="table-th hidden lg:table-cell w-[80px]">
					<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('duration')}>
						{t('colWait')}
						{@render sortIcon('duration')}
					</button>
				</th>
				<th class="table-th w-[70px]">
					<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('billsec')}>
						{t('duration')}
						{@render sortIcon('billsec')}
					</button>
				</th>
				<th class="table-th hidden lg:table-cell">
					<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('lastapp')}>
						{t('colApp')}
						{@render sortIcon('lastapp')}
					</button>
				</th>
				<th class="table-th hidden xl:table-cell max-w-[150px] truncate">
					<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('channel')}>
						{t('colInChannel')}
						{@render sortIcon('channel')}
					</button>
				</th>
				<th class="table-th hidden xl:table-cell max-w-[150px] truncate">
					<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('dstchannel')}>
						{t('colOutChannel')}
						{@render sortIcon('dstchannel')}
					</button>
				</th>
				<th class="table-th hidden xl:table-cell">
					<button class="flex items-center gap-1.5 font-semibold hover:text-slate-900 dark:hover:text-slate-200 transition-colors group" onclick={() => handleSort('remoteip')}>
						{t('remoteIp')}
						{@render sortIcon('remoteip')}
					</button>
				</th>
				<th class="table-th lg:w-[90px]">{t('audio')}</th>
				{#if showTechDetails}
					<th class="table-th w-14 text-center">{t('colDetails')}</th>
				{/if}
				<th class="table-th w-16">{t('notes')}</th>
				{#if allowDelete}
					<th class="table-th w-14 text-center">{t('delete')}</th>
				{/if}
			</tr>
		</thead>
		<tbody class="divide-y divide-slate-100 dark:divide-[#374151]/50">
			{#if loading}
				<TableSkeleton rows={10} {showTechDetails} {allowDelete} />
			{:else if calls.length === 0}
				<tr>
					<td colspan="14" class="h-32 sm:h-[70vh] sm:min-h-[400px]">
						<div class="flex items-center justify-center w-full h-full text-slate-500 text-sm font-medium">
							{t('noCallsFound')}
						</div>
					</td>
				</tr>
			{:else}
				{#each calls as call (call.id)}
					{@const dt = formatDateTime(call.calldate)}
					{@const statusBg = call.disposition === 'ANSWERED' ? 'bg-teal-50 dark:bg-[#173030] sm:bg-transparent sm:dark:bg-transparent' :
										   call.disposition === 'NO ANSWER' ? 'bg-blue-50 dark:bg-[#1d283c] sm:bg-transparent sm:dark:bg-transparent' :
										   call.disposition === 'BUSY' ? 'bg-orange-50 dark:bg-[#3a261a] sm:bg-transparent sm:dark:bg-transparent' :
										   'bg-red-50 dark:bg-[#381f21] sm:bg-transparent sm:dark:bg-transparent'}
					<tr class="table-row group">
						<td class={`table-td sticky left-0 z-10 !border-r-0 shadow-[inset_-1px_0_0_0_#e2e8f0] dark:shadow-[inset_-1px_0_0_0_#27272a] transition-colors group-hover:bg-slate-50 dark:group-hover:bg-[#1f1f22] sm:bg-white sm:dark:bg-[#18181b] ${statusBg}`}>
							<div class="font-bold text-slate-900 dark:text-white">{dt.date}</div>
							<div class="text-slate-500 dark:text-slate-400 text-[11px] font-medium">{dt.time}</div>
						</td>
						<td class="table-td hidden sm:table-cell w-20 text-center">
							<Tooltip text={call.disposition} position="top">
								<div class="flex justify-center items-center w-full">
									{#if call.disposition === 'ANSWERED'}
										<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-teal-500"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>
									{:else if call.disposition === 'NO ANSWER'}
										<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-blue-500"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>
									{:else if call.disposition === 'BUSY'}
										<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-orange-500"><circle cx="12" cy="12" r="10"/><line x1="8" x2="16" y1="12" y2="12"/></svg>
									{:else}
										<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-red-500"><circle cx="12" cy="12" r="10"/><line x1="15" x2="9" y1="9" y2="15"/><line x1="9" x2="15" y1="9" y2="15"/></svg>
									{/if}
								</div>
							</Tooltip>
						</td>
						<td class="table-td">
							<div class="font-medium text-slate-800 dark:text-slate-200">{call.src}</div>
							{#if formatCallerId(call.clid, call.src)}
								<Tooltip text={formatCallerId(call.clid, call.src)} position="top">
									<div class="text-[11px] text-slate-500 dark:text-slate-400 truncate max-w-[120px]">{formatCallerId(call.clid, call.src)}</div>
								</Tooltip>
							{/if}
						</td>
						<td class="table-td font-medium text-slate-800 dark:text-slate-200">{call.dst}</td>
						<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{call.dcontext}</td>
						
						<td class="table-td text-slate-900 dark:text-slate-100 font-medium hidden lg:table-cell">{formatTime(Math.max(0, call.duration - call.billsec))}</td>
						<td class="table-td text-slate-900 dark:text-slate-100 font-medium">{formatTime(call.billsec)}</td>
						
						<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden lg:table-cell">{call.lastapp}</td>
						<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{formatChannel(call.channel)}</td>
						<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{formatChannel(call.dstchannel)}</td>
						<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{call.remoteip || '-'}</td>
						
						<td class="table-td">
							{#if call.filename && call.filename !== 'none'}
								<div class="flex items-center justify-center">
										<button 
											class={`cursor-pointer flex items-center justify-center w-8 h-8 rounded-lg shrink-0 transition-all shadow-sm ${activeAudioCall?.id === call.id ? 'bg-teal-500 text-white border-0' : 'bg-transparent border border-blue-400/60 dark:border-blue-700 text-blue-500 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/30 hover:border-blue-500 dark:hover:border-blue-500'}`} 
											aria-label={t('playAudio')}
											onclick={(e) => { e.stopPropagation(); playAudio(call); }}
										>
											{#if activeAudioCall?.id === call.id && globalAudioPlaying}
												<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="drop-shadow-sm"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg>
											{:else if activeAudioCall?.id === call.id}
												<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="translate-x-[0.5px] drop-shadow-sm"><polygon points="5 3 19 12 5 21 5 3"/></svg>
											{:else}
												<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" class="translate-x-[0.5px]"><polygon points="5 3 19 12 5 21 5 3"/></svg>
											{/if}
										</button>
								</div>
							{:else}
								<div class="flex items-center justify-center">
									<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-slate-300 dark:text-slate-600"><circle cx="12" cy="12" r="10"/><line x1="4.93" y1="4.93" x2="19.07" y2="19.07"/></svg>
								</div>
							{/if}
						</td>

						{#if showTechDetails}
							<td class="table-td w-8 p-1">
								<div class="flex items-center justify-center">
									<InfoPopover {call} />
								</div>
							</td>
						{/if}
						<td class="table-td">
							<div class="flex items-center justify-center">
								<CommentPopover bind:comment={call.comment} onsave={() => addComment(call)} />
							</div>
						</td>
						{#if allowDelete}
							<td class="table-td w-14 p-2 text-center">
									<button class="w-8 h-8 rounded-lg inline-flex items-center justify-center text-red-400 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-900/30 transition-colors" onclick={(e) => { e.stopPropagation(); deleteCall(call); }} aria-label={t('delete')}>
										<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" /></svg>
									</button>
							</td>
						{/if}
					</tr>
				{/each}
			{/if}
		</tbody>
	</table>
</div>
