<script lang="ts">
	import { api } from '$lib/api';
	import { t } from '$lib/stores/i18n.svelte';
	import { settings } from '$lib/stores/settings.svelte';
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

	async function toggleExpand(call: CallRecord) {
		call.expanded = !call.expanded;
		if (call.expanded && !call.legs) {
			if (!call.linkedid) {
				console.warn('Cannot fetch legs: linkedid is empty');
				return;
			}
			call.loading_legs = true;
			try {
				const legs = await api.getCallLegs(call.linkedid);
				call.legs = legs;
			} catch (e) {
				console.error(e);
			} finally {
				call.loading_legs = false;
			}
		}
	}

	function getReadableDestination(leg: CallLeg): string {
		if (leg.dst && leg.dst !== 's') return leg.dst;
		
		const app = (leg.lastapp || '').toLowerCase();
		if (app.includes('dial')) return t('destDial');
		if (app.includes('playback') || app.includes('background') || leg.userfield === 'IVR') return t('destIVR');
		if (app.includes('queue')) return t('destQueue');
		if (app.includes('hangup')) return t('destHangup');
		if (app.includes('voicemail')) return t('destVoicemail');
		if (app.includes('record') || app.includes('mixmonitor')) return t('destRecord');
		
		return t('destSystem');
	}

	function translateDisposition(disp: string): string {
		if (disp.includes('ANSWERED')) return t('answered');
		if (disp.includes('NO ANSWER')) return t('noAnswer');
		if (disp.includes('BUSY')) return t('busy');
		if (disp.includes('FAILED')) return t('failed');
		return disp;
	}
</script>

<div class="table-container @container lg:min-h-0 lg:overflow-y-auto">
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
				<!-- removed channel columns -->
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
					{@const statusBg = call.disposition.includes('ANSWERED') ? 'bg-teal-50 dark:bg-[#173030] sm:bg-transparent sm:dark:bg-transparent' :
										   call.disposition.includes('NO ANSWER') ? 'bg-blue-50 dark:bg-[#1d283c] sm:bg-transparent sm:dark:bg-transparent' :
										   call.disposition.includes('BUSY') ? 'bg-orange-50 dark:bg-[#3a261a] sm:bg-transparent sm:dark:bg-transparent' :
										   'bg-red-50 dark:bg-[#381f21] sm:bg-transparent sm:dark:bg-transparent'}
					{@const badgeBg = call.disposition.includes('ANSWERED') ? 'bg-teal-500' :
											call.disposition.includes('NO ANSWER') ? 'bg-blue-500' :
											call.disposition.includes('BUSY') ? 'bg-orange-500' :
											'bg-red-500'}
					<tr class="table-row group">
						<td class={`table-td sticky left-0 z-10 !border-r-0 shadow-[inset_-1px_0_0_0_#e2e8f0] dark:shadow-[inset_-1px_0_0_0_#27272a] transition-colors group-hover:bg-slate-50 dark:group-hover:bg-[#1f1f22] sm:bg-white sm:dark:bg-[#18181b] ${statusBg}`}>
							<div class="flex items-center gap-2">
								<div>
									<div class="font-bold text-slate-900 dark:text-white">{dt.date}</div>
									<div class="text-slate-500 dark:text-slate-400 text-[11px] font-medium">{dt.time}</div>
								</div>
								{#if call.legs_count && call.legs_count > 1}
									<div class="flex items-center gap-1.5 ml-1">
										<button 
											class={`flex items-center gap-0.5 pl-2 pr-1 h-5 text-xs font-bold text-white ${badgeBg} rounded-full transition-all hover:brightness-110 shadow-sm`}
											onclick={(e) => { e.stopPropagation(); toggleExpand(call); }}
											title="{call.legs_count} {t('steps')}"
										>
											<span style="padding-top: 1px;" class="leading-none">{call.legs_count}</span>
											<svg class="w-3.5 h-3.5 transition-transform duration-200 {call.expanded ? 'rotate-180' : ''}" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M19 9l-7 7-7-7"/></svg>
										</button>
										{#if call.userfield === 'IVR' || call.lastapp === 'Playback' || call.lastapp === 'Background'}
											<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md bg-orange-100 text-orange-700 dark:bg-orange-900/30 dark:text-orange-400 font-medium text-[10px] whitespace-nowrap" title={t('legPlayback')}><svg xmlns="http://www.w3.org/2000/svg" class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.536 8.464a5 5 0 010 7.072m2.828-9.9a9 9 0 010 12.728M5.586 15H4a1 1 0 01-1-1v-4a1 1 0 011-1h1.586l4.707-4.707C10.923 3.663 12 4.109 12 5v14c0 .891-1.077 1.337-1.707.707L5.586 15z"></path></svg></span>
										{/if}
									</div>
								{:else if call.userfield === 'IVR' || call.lastapp === 'Playback' || call.lastapp === 'Background'}
									<div class="flex items-center gap-1.5 ml-1">
										<span class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md bg-orange-100 text-orange-700 dark:bg-orange-900/30 dark:text-orange-400 font-medium text-[10px] whitespace-nowrap" title={t('legPlayback')}><svg xmlns="http://www.w3.org/2000/svg" class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.536 8.464a5 5 0 010 7.072m2.828-9.9a9 9 0 010 12.728M5.586 15H4a1 1 0 01-1-1v-4a1 1 0 011-1h1.586l4.707-4.707C10.923 3.663 12 4.109 12 5v14c0 .891-1.077 1.337-1.707.707L5.586 15z"></path></svg></span>
									</div>
								{/if}
							</div>
						</td>
						<td class="table-td hidden sm:table-cell w-20 text-center">
							<Tooltip text={translateDisposition(call.disposition)} position="top">
								<div class="flex justify-center items-center w-full">
									{#if call.disposition.includes('ANSWERED')}
										<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-teal-500"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>
									{:else if call.disposition.includes('NO ANSWER')}
										<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-blue-500"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>
									{:else if call.disposition.includes('BUSY')}
										<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-orange-500"><circle cx="12" cy="12" r="10"/><line x1="8" x2="16" y1="12" y2="12"/></svg>
									{:else}
										<svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-red-500"><circle cx="12" cy="12" r="10"/><line x1="15" x2="9" y1="9" y2="15"/><line x1="9" x2="15" y1="9" y2="15"/></svg>
									{/if}
								</div>
							</Tooltip>
						</td>
						<td class="table-td">
							<div class="flex items-center gap-1.5 flex-wrap">
								<span class="font-medium text-slate-800 dark:text-slate-200">{call.src}</span>
								{#if formatCallerId(call.clid, call.src)}
									<Tooltip text={formatCallerId(call.clid, call.src)} position="top">
										<span class="text-[11px] font-medium text-slate-600 dark:text-slate-300 truncate max-w-[120px]">{formatCallerId(call.clid, call.src)}</span>
									</Tooltip>
								{/if}
							</div>
							{#if showTechDetails && call.channel}
								<div class="text-[10px] font-medium text-slate-500 dark:text-slate-400 mt-1" title="{t('incomingChannel')}: {call.channel}">
									<svg xmlns="http://www.w3.org/2000/svg" class="w-3 h-3 inline-block opacity-70 -mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z"></path></svg>
									{formatChannel(call.channel)}
								</div>
							{/if}
						</td>
						<td class="table-td">
							<div class="font-medium text-slate-800 dark:text-slate-200">
								{call.dst}
							</div>
							{#if showTechDetails && call.dstchannel}
								<div class="text-[10px] font-medium text-slate-500 dark:text-slate-400 mt-1" title="{t('outgoingChannel')}: {call.dstchannel}">
									<svg xmlns="http://www.w3.org/2000/svg" class="w-3 h-3 inline-block opacity-70 -mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z"></path></svg>
									{formatChannel(call.dstchannel)}
								</div>
							{/if}
						</td>
						<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{call.dcontext}</td>
						
						<td class="table-td text-slate-900 dark:text-slate-100 font-medium hidden lg:table-cell">{formatTime(Math.max(0, call.duration - call.billsec))}</td>
						<td class="table-td text-slate-900 dark:text-slate-100 font-medium">{formatTime(call.billsec)}</td>
						
						<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden lg:table-cell">{call.lastapp}</td>
						<!-- removed channel columns -->
						<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{call.remoteip || '-'}</td>
						
						<td class="table-td">
							{#if call.filename && call.filename !== 'none'}
								{#if call.legs_count > 1}
									<div class="flex items-center justify-center relative">
										<div class="flex items-center justify-center w-8 h-8 rounded-lg shrink-0 text-slate-400 dark:text-slate-500 bg-slate-50 dark:bg-[#202023] border border-slate-200 dark:border-slate-700/50" title={t('complexCallAudio') || 'Audio tracks'}>
											<svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M2 6a4 4 0 0 1 4-4h12a4 4 0 0 1 4 4v12a4 4 0 0 1-4 4H6a4 4 0 0 1-4-4V6z"/><circle cx="8" cy="12" r="2"/><circle cx="16" cy="12" r="2"/><line x1="10" y1="12" x2="14" y2="12"/></svg>
										</div>
										<span class="absolute -top-1.5 -right-1.5 bg-indigo-500 text-white text-[9px] font-bold px-1 py-0.5 rounded-full border-2 border-white dark:border-[#18181b] shadow-sm leading-none min-w-[18px] text-center">{call.recordings_count}</span>
									</div>
								{:else}
									<div class="flex items-center justify-center relative">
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
								{/if}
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
					
					{#if call.expanded}
						<tr>
							<td colspan="100" class="p-0 border-b border-slate-100 dark:border-[#374151]/50 bg-slate-100/60 dark:bg-black/20">
									{#if call.loading_legs}
									<div class="py-8 px-4 sm:px-8 shadow-[inset_0_3px_6px_rgba(0,0,0,0.04)] dark:shadow-[inset_0_3px_6px_rgba(0,0,0,0.2)] flex justify-center items-center gap-2 text-sm text-slate-500">
										<svg class="animate-spin h-4 w-4 text-teal-500" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
						{t('loadingData')}
									</div>
								{:else if call.legs && call.legs.length > 0}
									<div class="p-3 px-4 sm:px-8 shadow-[inset_0_3px_6px_rgba(0,0,0,0.04)] dark:shadow-[inset_0_3px_6px_rgba(0,0,0,0.2)] flex flex-col items-start w-full gap-2.5">
										{#each call.legs as leg}
											{@render callLegRow(leg)}
										{/each}
									</div>

								{:else}
									<div class="py-8 px-4 sm:px-8 shadow-[inset_0_3px_6px_rgba(0,0,0,0.04)] dark:shadow-[inset_0_3px_6px_rgba(0,0,0,0.2)] text-center text-sm text-slate-500">
										{t('noData')}
									</div>
								{/if}
							</td>
						</tr>
					{/if}
				{/each}

				{#snippet callLegRow(leg)}
					{@const ldt = formatDateTime(leg.calldate)}
					<div class="grid grid-cols-1 lg:grid-cols-[200px_1fr_170px] gap-3 lg:gap-4 py-3 lg:py-2 px-5 rounded-2xl lg:rounded-full border border-slate-200/60 dark:border-[#374151]/50 bg-white dark:bg-[#27272a] hover:border-slate-300 dark:hover:border-slate-600 transition-colors w-[calc(100cqw-2rem)] sm:w-[calc(100cqw-4rem)] lg:w-full max-w-6xl sticky left-4 sm:left-8">
						
						<!-- Left: Time & Action -->
						<div class="flex items-center justify-center lg:justify-start gap-4">
							<div class="flex flex-col w-[60px] shrink-0">
								<span class="text-[11px] text-slate-400 dark:text-slate-500 font-medium leading-none">{ldt.date}</span>
								<span class="text-[13px] text-slate-700 dark:text-slate-300 font-semibold mt-1">{ldt.time}</span>
							</div>
							
							<!-- Action Badge -->
							{#if leg.userfield === 'IVR' || leg.lastapp === 'Playback' || leg.lastapp === 'Background'}
								<span class="inline-flex items-center gap-2 px-2.5 py-1 rounded-xl bg-orange-100 text-orange-700 dark:bg-orange-900/30 dark:text-orange-400 min-w-[90px]">
									<svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.536 8.464a5 5 0 010 7.072m2.828-9.9a9 9 0 010 12.728M5.586 15H4a1 1 0 01-1-1v-4a1 1 0 011-1h1.586l4.707-4.707C10.923 3.663 12 4.109 12 5v14c0 .891-1.077 1.337-1.707.707L5.586 15z"></path></svg>
									<span class="flex flex-col items-start justify-center">
										<span class="font-medium text-[11px] leading-tight">{t('legPlayback')}</span>
										<span class="text-[9px] opacity-60 font-mono leading-tight mt-[1px]">{leg.lastapp || 'IVR'}</span>
									</span>
								</span>
							{:else if leg.lastapp === 'Queue' || leg.lastapp === 'AppQueue'}
								<span class="inline-flex items-center gap-2 px-2.5 py-1 rounded-xl bg-purple-100 text-purple-700 dark:bg-purple-900/30 dark:text-purple-400 min-w-[90px]">
									<svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
									<span class="flex flex-col items-start justify-center">
										<span class="font-medium text-[11px] leading-tight">{t('legQueue')}</span>
										<span class="text-[9px] opacity-60 font-mono leading-tight mt-[1px]">{leg.lastapp}</span>
									</span>
								</span>
							{:else if leg.lastapp === 'Dial' || leg.lastapp === 'AppDial'}
								<span class="inline-flex items-center gap-2 px-2.5 py-1 rounded-xl bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400 min-w-[90px]">
									<svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z"></path></svg>
									<span class="flex flex-col items-start justify-center">
										<span class="font-medium text-[11px] leading-tight">{t('legDial')}</span>
										<span class="text-[9px] opacity-60 font-mono leading-tight mt-[1px]">{leg.lastapp}</span>
									</span>
								</span>
							{:else if leg.lastapp === 'Hangup'}
								<span class="inline-flex items-center gap-2 px-2.5 py-1 rounded-xl bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400 min-w-[90px]">
									<svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
									<span class="flex flex-col items-start justify-center">
										<span class="font-medium text-[11px] leading-tight">{t('legHangup')}</span>
										<span class="text-[9px] opacity-60 font-mono leading-tight mt-[1px]">{leg.lastapp}</span>
									</span>
								</span>
							{:else}
								<span class="inline-flex items-center gap-2 px-2.5 py-1 rounded-xl bg-slate-100 text-slate-700 dark:bg-slate-700 dark:text-slate-300 min-w-[90px]">
									<svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 9l3 3-3 3m5 0h3M5 20h14a2 2 0 002-2V6a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"></path></svg>
									<span class="flex flex-col items-start justify-center">
										<span class="font-medium text-[11px] leading-tight">{t('legSystem')}</span>
										<span class="text-[9px] opacity-60 font-mono leading-tight mt-[1px]">{leg.lastapp || 'Internal'}</span>
									</span>
								</span>
							{/if}
						</div>

						<!-- Center: Route (Src -> Dst) -->
						<div class="grid grid-cols-[1fr_60px_1fr] items-center w-full">
							<!-- Source -->
							<div class="flex flex-col items-end text-right">
								<span class="font-semibold text-slate-800 dark:text-slate-200 text-[14px]">{leg.src}</span>
								{#if formatCallerId(leg.clid, leg.src)}
									<div class="text-[11px] text-slate-500 dark:text-slate-400 truncate max-w-[140px] leading-tight mt-0.5" title={formatCallerId(leg.clid, leg.src)}>
										{formatCallerId(leg.clid, leg.src)}
									</div>
								{/if}
								{#if leg.channel}
									<div class="text-[11px] text-slate-400 dark:text-slate-500 flex items-center gap-1.5 mt-0.5" title={leg.channel}>
										{leg.channel.split('-')[0]}
										<svg xmlns="http://www.w3.org/2000/svg" class="w-3 h-3 opacity-60" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z"></path></svg>
									</div>
								{/if}
							</div>

							<!-- Arrow -->
							<div class="text-slate-300 dark:text-slate-600 flex justify-center">
								<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><line x1="5" y1="12" x2="19" y2="12"></line><polyline points="12 5 19 12 12 19"></polyline></svg>
							</div>

							<!-- Destination -->
							<div class="flex flex-col items-start text-left">
								{#if leg.dst && leg.dst !== 's'}
									<span class="font-semibold text-slate-800 dark:text-slate-200 text-[14px]">{leg.dst}</span>
								{:else}
									<span class="font-medium italic text-slate-500 dark:text-slate-400 text-[13px]">{getReadableDestination(leg)}</span>
								{/if}
								{#if leg.dstchannel}
									<div class="text-[11px] text-slate-400 dark:text-slate-500 flex items-center gap-1.5 mt-0.5" title={leg.dstchannel}>
										<svg xmlns="http://www.w3.org/2000/svg" class="w-3 h-3 opacity-60" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 5a2 2 0 012-2h3.28a1 1 0 01.948.684l1.498 4.493a1 1 0 01-.502 1.21l-2.257 1.13a11.042 11.042 0 005.516 5.516l1.13-2.257a1 1 0 011.21-.502l4.493 1.498a1 1 0 01.684.949V19a2 2 0 01-2 2h-1C9.716 21 3 14.284 3 6V5z"></path></svg>
										{leg.dstchannel.split('-')[0]}
									</div>
								{/if}
							</div>
						</div>

						<!-- Right: Duration, Audio & Status -->
						<div class="flex items-center gap-5 justify-between lg:justify-end min-w-[140px] pt-2 lg:pt-0 border-t border-slate-100 dark:border-[#374151]/50 lg:border-t-0">
							<div class="text-slate-600 dark:text-slate-400 font-medium text-[13px] flex items-center gap-1.5" title={t('duration')}>
								<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="opacity-70"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>
								{formatTime(leg.billsec)}
							</div>

							{#if leg.filename && leg.filename !== 'none'}
								<button 
									class={`cursor-pointer flex items-center justify-center w-7 h-7 rounded-lg shrink-0 transition-all shadow-sm ${activeAudioCall?.id === leg.id ? 'bg-teal-500 text-white border-0' : 'bg-transparent border border-blue-400/60 dark:border-blue-700 text-blue-500 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/30 hover:border-blue-500 dark:hover:border-blue-500'}`} 
									aria-label={t('playAudio')}
									onclick={(e) => { e.stopPropagation(); playAudio(leg); }}
								>
									{#if activeAudioCall?.id === leg.id && globalAudioPlaying}
										<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="drop-shadow-sm"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg>
									{:else if activeAudioCall?.id === leg.id}
										<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="translate-x-[0.5px] drop-shadow-sm"><polygon points="5 3 19 12 5 21 5 3"/></svg>
									{:else}
										<svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" class="translate-x-[0.5px]"><polygon points="5 3 19 12 5 21 5 3"/></svg>
									{/if}
								</button>
							{/if}
							{#if leg.disposition.includes('ANSWERED')}
								<span class="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-wider font-bold px-2.5 py-1 rounded-full border bg-teal-50 border-teal-200 text-teal-700 dark:bg-[#173030] dark:border-[#173030] dark:text-teal-400">
									<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" class="-mt-[1px]"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>
									<span class="mt-[1px]">{translateDisposition(leg.disposition)}</span>
								</span>
							{:else if leg.disposition.includes('NO ANSWER')}
								<span class="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-wider font-bold px-2.5 py-1 rounded-full border bg-blue-50 border-blue-200 text-blue-700 dark:bg-blue-900/30 dark:border-blue-900/30 dark:text-blue-400">
									<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" class="-mt-[1px]"><circle cx="12" cy="12" r="10"/><line x1="12" x2="12" y1="8" y2="12"/><line x1="12" x2="12.01" y1="16" y2="16"/></svg>
									<span class="mt-[1px]">{translateDisposition(leg.disposition)}</span>
								</span>
							{:else if leg.disposition.includes('BUSY')}
								<span class="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-wider font-bold px-2.5 py-1 rounded-full border bg-orange-50 border-orange-200 text-orange-700 dark:bg-orange-900/30 dark:border-orange-900/30 dark:text-orange-400">
									<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" class="-mt-[1px]"><circle cx="12" cy="12" r="10"/><line x1="8" x2="16" y1="12" y2="12"/></svg>
									<span class="mt-[1px]">{translateDisposition(leg.disposition)}</span>
								</span>
							{:else}
								<span class="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-wider font-bold px-2.5 py-1 rounded-full border bg-red-50 border-red-200 text-red-700 dark:bg-red-900/30 dark:border-red-900/30 dark:text-red-400">
									<svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" class="-mt-[1px]"><circle cx="12" cy="12" r="10"/><line x1="15" x2="9" y1="9" y2="15"/><line x1="9" x2="15" y1="9" y2="15"/></svg>
									<span class="mt-[1px]">{translateDisposition(leg.disposition)}</span>
								</span>
							{/if}
						</div>
						
					</div>
				{/snippet}
			{/if}
		</tbody>
	</table>
</div>
