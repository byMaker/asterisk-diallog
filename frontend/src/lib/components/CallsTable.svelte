<script lang="ts">
	import Icon from '$lib/components/Icon.svelte';
	import { api } from '$lib/api';
	import { t } from '$lib/stores/i18n.svelte';
	import { settings } from '$lib/stores/settings.svelte';
	import { tooltip } from '$lib/actions/tooltip';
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
	}: {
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
		playAudio: (call: CallRecord, withTranscript?: boolean) => void;
		addComment: (call: CallRecord) => void;
	} = $props();

	async function toggleExpand(call: CallRecord) {
		call.expanded = !call.expanded;
		if (call.expanded && !call.legs) {
			if (!call.linkedid) {
				console.warn('Cannot fetch legs: linkedid is empty');
				return;
			}
			call.loading_legs = true;
			try {
				const legs = await api.getCallLegs(call.linkedid, settings.enableSTT);
				call.legs = legs;
			} catch (e) {
				console.error(e);
			} finally {
				call.loading_legs = false;
			}
		}
	}

	function getReadableDestination(leg: any): string {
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
		if (disp.includes('AUTOANSWER')) return t('autoAnswer');
		if (disp.includes('NO ANSWER')) return t('noAnswer');
		if (disp.includes('BUSY')) return t('busy');
		if (disp.includes('FAILED')) return t('failed');
		return disp;
	}

	function translateApp(app: string): string {
		if (!app) return '-';
		const lower = app.toLowerCase();
		if (lower.includes('dial')) return t('legDial');
		if (lower.includes('playback') || lower.includes('background') || lower.includes('ivr')) return t('legPlayback');
		if (lower.includes('queue')) return t('legQueue');
		if (lower.includes('hangup')) return t('destHangup');
		if (lower.includes('voicemail')) return t('destVoicemail');
		return app;
	}
</script>

<div class="table-container @container lg:min-h-0 lg:overflow-y-auto">
	<table class="table-base">
		{#snippet sortIcon(column: string)}
			{#if sortBy !== column}
				<Icon name="icon_25" class="w-3.5 h-3.5 text-slate-300 dark:text-slate-600 shrink-0 transition-colors group-hover:text-slate-400" />
			{:else if sortDir === 'asc'}
				<Icon name="icon_26" class="w-3.5 h-3.5 text-teal-500 shrink-0" />
			{:else}
				<Icon name="icon_27" class="w-3.5 h-3.5 text-teal-500 shrink-0" />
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
			{/if}
		</tbody>
		
		{#if !loading && calls.length > 0}
			{#each calls as call (call.id)}
				{@const dt = formatDateTime(call.calldate)}
				{@const status = call.business_status || call.disposition}
				{@const isAnswered = status.includes('ANSWERED')}
				{@const isAutoAnswer = status.includes('AUTOANSWER')}
				{@const isNoAnswer = status.includes('NO ANSWER')}
				{@const isBusy = status.includes('BUSY')}
				{@const formattedCallerId = formatCallerId(call.clid, call.src)}
				{@const translatedDisp = translateDisposition(status)}
				{@const statusBg = isAnswered ? 'bg-green-50 dark:bg-[#1a3321] sm:bg-transparent sm:dark:bg-transparent' :
									   isAutoAnswer ? 'bg-blue-50 dark:bg-[#1d283c] sm:bg-transparent sm:dark:bg-transparent' :
									   isNoAnswer ? 'bg-slate-50 dark:bg-[#1f2937] sm:bg-transparent sm:dark:bg-transparent' :
									   isBusy ? 'bg-amber-50 dark:bg-[#332512] sm:bg-transparent sm:dark:bg-transparent' :
									   'bg-red-50 dark:bg-[#381f21] sm:bg-transparent sm:dark:bg-transparent'}
				{@const badgeBg = isAnswered ? 'bg-green-500' :
										isAutoAnswer ? 'bg-blue-500' :
										isNoAnswer ? 'bg-slate-400' :
										isBusy ? 'bg-amber-500' :
										'bg-red-500'}
				<tbody class="group border-b border-slate-100 dark:border-[#374151]/50 last:border-b-0">
					<tr class="table-row transition-colors group-hover:bg-slate-50/80 dark:group-hover:bg-[#1f1f22]">
						<td class="table-td sticky left-0 z-10 !border-r-0 shadow-[inset_-1px_0_0_0_#e2e8f0] dark:shadow-[inset_-1px_0_0_0_#27272a] transition-colors group-hover:bg-slate-50 dark:group-hover:bg-[#1f1f22] sm:bg-white sm:dark:bg-[#18181b] {statusBg}">
							<div class="absolute left-0 top-0 bottom-0 w-[3px] {badgeBg} opacity-0 group-hover:opacity-100 transition-opacity"></div>
							<div class="flex items-center gap-2">
								<div>
									<div class="font-bold text-slate-900 dark:text-white">{dt.date}</div>
									<div class="text-slate-500 dark:text-slate-400 text-[11px] font-medium">{dt.time}</div>
								</div>
								{#if call.legs_count && call.legs_count > 1}
									<div class="flex items-center gap-1.5 ml-1">
										<button 
											class="flex items-center gap-0.5 pl-2 pr-1 h-5 text-xs font-bold text-white {badgeBg} rounded-full transition-all duration-200 hover:scale-105 hover:shadow-md hover:brightness-110 shadow-sm"
											onclick={(e) => { e.stopPropagation(); toggleExpand(call); }}
										>
											<span style="padding-top: 1px;" class="leading-none">{call.legs_count}</span>
											<Icon name="icon_27" class="w-3.5 h-3.5 transition-transform duration-200 {call.expanded ? 'rotate-180' : ''}" />
										</button>
									</div>
								{/if}
							</div>
						</td>
						<td class="table-td hidden sm:table-cell w-20 text-center">
							<div class="relative flex justify-center items-center group w-full h-full" use:tooltip={{ text: translatedDisp, position: 'top' }}>
								{#if isAnswered}
									<Icon name="icon_14" class="text-green-500 w-[18px] h-[18px]" />
								{:else if isAutoAnswer}
									<Icon name="icon_73" class="text-blue-500 w-[18px] h-[18px]" />
								{:else if isNoAnswer}
									<Icon name="icon_15" class="text-slate-400 w-[18px] h-[18px]" />
								{:else if isBusy}
									<Icon name="icon_16" class="text-amber-500 w-[18px] h-[18px]" />
								{:else}
									<Icon name="icon_17" class="text-red-500 w-[18px] h-[18px]" />
								{/if}
							</div>
						</td>

						<td class="table-td">
							<div class="flex items-center gap-1.5 flex-wrap">
								<span class="font-medium text-slate-800 dark:text-slate-200">{call.src}</span>
								{#if formattedCallerId}
									<div class="relative inline-flex group" use:tooltip={{ text: formattedCallerId, position: 'top' }}>
										<span class="text-[11px] font-medium text-slate-600 dark:text-slate-300 truncate max-w-[120px]">{formattedCallerId}</span>
									</div>
								{/if}
							</div>
							{#if call.channel}
								<div class="text-[10px] font-medium text-slate-500 dark:text-slate-400 mt-1" title="{t('incomingChannel')}: {call.channel}">
									<Icon name="icon_29" class="w-2.5 h-2.5 inline-block mr-0.5 align-text-bottom opacity-70" />
									{formatChannel(call.channel)}
								</div>
							{/if}
						</td>
						<td class="table-td">
							<div class="font-medium text-slate-800 dark:text-slate-200 flex items-center gap-1.5">
								<span>{call.dst}</span>
								{#if call.unique_dst_count && call.unique_dst_count > 1}
									<span class="inline-flex items-center justify-center px-1.5 min-w-[20px] h-5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-500 dark:text-slate-400 text-[11px] font-bold ring-1 ring-inset ring-slate-200 dark:ring-[#374151] cursor-default" use:tooltip={{ text: t('uniqueDestinations'), position: 'top' }}>
										{call.unique_dst_count}
									</span>
								{/if}
							</div>
							{#if call.dstchannel}
								<div class="text-[10px] font-medium text-slate-500 dark:text-slate-400 mt-1" title="{t('outgoingChannel')}: {call.dstchannel}">
									<Icon name="icon_29" class="w-2.5 h-2.5 inline-block mr-0.5 align-text-bottom opacity-70" />
									{formatChannel(call.dstchannel)}
								</div>
							{/if}
						</td>
						<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{call.dcontext}</td>
						
						<td class="table-td text-slate-900 dark:text-slate-100 font-medium hidden lg:table-cell">
							{formatTime(Math.max(0, call.duration - call.billsec))}
						</td>
						<td class="table-td text-slate-900 dark:text-slate-100 font-medium">
							{#if call.legs_count && call.legs_count > 1}
								<div class="flex items-center text-slate-400 dark:text-slate-500" title={t('duration')}>
									<Icon name="icon_41" class="w-4 h-4 opacity-70" />
								</div>
							{:else}
								{formatTime(call.billsec)}
							{/if}
						</td>
						
						<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden lg:table-cell">{call.lastapp || '-'}</td>
						<!-- removed channel columns -->
						<td class="table-td font-medium text-slate-800 dark:text-slate-200 hidden xl:table-cell">{call.remoteip || '-'}</td>
						
						<td class="table-td">
							{#if call.filename && call.filename !== 'none'}
								{#if call.recordings_count && call.recordings_count > 1}
									<div class="flex items-center justify-center">
										<span class="inline-flex items-center justify-center gap-1.5 px-2.5 h-8 rounded-lg bg-transparent border border-blue-400/60 dark:border-blue-700 text-blue-500 dark:text-blue-400 shadow-sm" title={t('complexCallAudio') || 'Audio tracks'}>
											<Icon name="icon_30" class="w-4 h-4 shrink-0" />
											<span class="font-bold text-[12px] leading-none">{call.recordings_count}</span>
										</span>
									</div>
								{:else}
									<div class="flex items-center justify-center relative">
										{#if settings.enableSTT && call.transcript}
											<div class="flex items-center">
												<button 
													class="cursor-pointer flex items-center justify-center w-8 h-8 rounded-l-lg shrink-0 transition-all shadow-sm relative border-r-0 z-0 hover:z-20 focus:z-20 {activeAudioCall?.id === call.id ? 'bg-teal-500 text-white border-transparent' : 'bg-transparent border border-blue-400/60 dark:border-blue-700 text-blue-500 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/30'}" 
													aria-label={t('playAudio')}
													use:tooltip={{ text: t('playAudio'), position: 'top' }}
													onclick={(e) => { e.stopPropagation(); playAudio(call, false); }}
												>
													{#if activeAudioCall?.id === call.id && globalAudioPlaying}
														<Icon name="icon_31" class="drop-shadow-sm w-4 h-4" />
													{:else if activeAudioCall?.id === call.id}
														<Icon name="icon_32" class="translate-x-[0.5px] drop-shadow-sm w-4 h-4" />
													{:else}
														<Icon name="icon_33" class="translate-x-[0.5px] w-4 h-4" />
													{/if}
												</button>
												<button 
													class="cursor-pointer flex items-center justify-center w-8 h-8 rounded-r-lg shrink-0 transition-all shadow-sm bg-transparent border border-teal-400/60 dark:border-teal-700 text-teal-500 dark:text-teal-400 hover:bg-teal-50 dark:hover:bg-teal-900/30 z-10 hover:z-20 focus:z-20 relative" 
													aria-label={t('playWithTranscript') || 'Play STT'}
													use:tooltip={{ text: t('playWithTranscript'), position: 'top' }}
													onclick={(e) => { e.stopPropagation(); playAudio(call, true); }}
												>
													<Icon name="icon_74" class="w-4 h-4" />
												</button>
											</div>
										{:else}
											<button 
												class="cursor-pointer flex items-center justify-center w-8 h-8 rounded-lg shrink-0 transition-all shadow-sm {activeAudioCall?.id === call.id ? 'bg-teal-500 text-white border-transparent' : 'bg-transparent border border-blue-400/60 dark:border-blue-700 text-blue-500 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/30'}" 
												aria-label={t('playAudio')}
												use:tooltip={{ text: t('playAudio'), position: 'top' }}
												onclick={(e) => { e.stopPropagation(); playAudio(call, false); }}
											>
												{#if activeAudioCall?.id === call.id && globalAudioPlaying}
													<Icon name="icon_31" class="drop-shadow-sm w-4 h-4" />
												{:else if activeAudioCall?.id === call.id}
													<Icon name="icon_32" class="translate-x-[0.5px] drop-shadow-sm w-4 h-4" />
												{:else}
													<Icon name="icon_33" class="translate-x-[0.5px] w-4 h-4" />
												{/if}
											</button>
										{/if}
									</div>
								{/if}
							{:else}
								<div class="flex items-center justify-center">
									<Icon name="icon_34" class="text-slate-300 dark:text-slate-600 w-4 h-4" />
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
										<Icon name="icon_35" class="w-4 h-4" />
									</button>
							</td>
						{/if}
					</tr>
					
					{#if call.expanded}
						<tr>
							<td colspan="100" class="p-0 bg-slate-50/50 dark:bg-black/20 transition-colors duration-200 group-hover:bg-slate-100/80 dark:group-hover:bg-black/40 relative">
								<div class="absolute left-0 top-0 bottom-0 w-[3px] {badgeBg} opacity-0 group-hover:opacity-100 transition-opacity z-20"></div>
									{#if call.loading_legs}
									<div class="py-8 px-4 sm:px-8 shadow-[inset_0_3px_6px_rgba(0,0,0,0.04)] dark:shadow-[inset_0_3px_6px_rgba(0,0,0,0.2)] flex justify-center items-center gap-2 text-sm text-slate-500">
										<Icon name="icon_36" class="animate-spin h-4 w-4 text-teal-500" />
						{t('loadingData')}
									</div>
								{:else if call.legs && call.legs.length > 0}
									<div class="p-3 px-4 sm:px-8 shadow-[inset_0_3px_6px_rgba(0,0,0,0.04)] dark:shadow-[inset_0_3px_6px_rgba(0,0,0,0.2)] flex flex-col items-start w-full gap-2.5">
										{#each call.legs as leg (leg.id)}
											{@render callLegRow(leg, call)}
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
				</tbody>
			{/each}
		{/if}

				{#snippet callLegRow(leg: any, parentCall: any)}
					{@const ldt = formatDateTime(leg.calldate)}
					{@const legCallerId = formatCallerId(leg.clid, leg.src)}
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
									<Icon name="icon_28" class="w-3.5 h-3.5 shrink-0" />
									<span class="flex flex-col items-start justify-center">
										<span class="font-medium text-[11px] leading-tight">{t('legPlayback')}</span>
										<span class="text-[9px] opacity-60 font-mono leading-tight mt-[1px]">{leg.lastapp || 'IVR'}</span>
									</span>
								</span>
							{:else if leg.lastapp === 'Queue' || leg.lastapp === 'AppQueue'}
								<span class="inline-flex items-center gap-2 px-2.5 py-1 rounded-xl bg-purple-100 text-purple-700 dark:bg-purple-900/30 dark:text-purple-400 min-w-[90px]">
									<Icon name="icon_37" class="w-3.5 h-3.5 shrink-0" />
									<span class="flex flex-col items-start justify-center">
										<span class="font-medium text-[11px] leading-tight">{t('legQueue')}</span>
										<span class="text-[9px] opacity-60 font-mono leading-tight mt-[1px]">{leg.lastapp}</span>
									</span>
								</span>
							{:else if leg.lastapp === 'Dial' || leg.lastapp === 'AppDial'}
								<span class="inline-flex items-center gap-2 px-2.5 py-1 rounded-xl bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400 min-w-[90px]">
									<Icon name="icon_29" class="w-3.5 h-3.5 shrink-0" />
									<span class="flex flex-col items-start justify-center">
										<span class="font-medium text-[11px] leading-tight">{t('legDial')}</span>
										<span class="text-[9px] opacity-60 font-mono leading-tight mt-[1px]">{leg.lastapp}</span>
									</span>
								</span>
							{:else if leg.lastapp === 'Hangup'}
								<span class="inline-flex items-center gap-2 px-2.5 py-1 rounded-xl bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400 min-w-[90px]">
									<Icon name="icon_38" class="w-3.5 h-3.5 shrink-0" />
									<span class="flex flex-col items-start justify-center">
										<span class="font-medium text-[11px] leading-tight">{t('legHangup')}</span>
										<span class="text-[9px] opacity-60 font-mono leading-tight mt-[1px]">{leg.lastapp}</span>
									</span>
								</span>
							{:else}
								<span class="inline-flex items-center gap-2 px-2.5 py-1 rounded-xl bg-slate-100 text-slate-700 dark:bg-slate-700 dark:text-slate-300 min-w-[90px]">
									<Icon name="icon_39" class="w-3.5 h-3.5 shrink-0" />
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
								{#if legCallerId}
									<div class="text-[11px] text-slate-500 dark:text-slate-400 truncate max-w-[140px] leading-tight mt-0.5" title={legCallerId}>
										{legCallerId}
									</div>
								{/if}
								{#if leg.channel}
									<div class="text-[11px] text-slate-400 dark:text-slate-500 flex items-center justify-end gap-1.5 mt-0.5" title={leg.channel}>
										<span class="truncate max-w-[140px]">{formatChannel(leg.channel)}</span>
										<Icon name="icon_29" class="w-3 h-3 opacity-70" />
									</div>
								{/if}
							</div>

							<!-- Arrow -->
							<div class="text-slate-300 dark:text-slate-600 flex justify-center">
								<Icon name="icon_40" class="w-5 h-5" />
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
											<Icon name="icon_29" class="w-3 h-3 opacity-70" />
											<span class="truncate max-w-[140px]">{formatChannel(leg.dstchannel)}</span>
										</div>
									{/if}
							</div>
						</div>

						<!-- Right: Duration, Audio & Status -->
						<div class="flex items-center gap-5 justify-between lg:justify-end min-w-[140px] pt-2 lg:pt-0 border-t border-slate-100 dark:border-[#374151]/50 lg:border-t-0">
							<div class="flex items-center gap-3">
								{#if leg.duration - leg.billsec > 0}
									<div class="text-slate-600 dark:text-slate-400 font-medium text-[13px] flex items-center gap-1.5" title={t('colWait')}>
										<Icon name="icon_72" class="opacity-70 w-3.5 h-3.5" />
										{formatTime(leg.duration - leg.billsec)}
									</div>
								{/if}
								<div class="text-slate-600 dark:text-slate-400 font-medium text-[13px] flex items-center gap-1.5" title={t('duration')}>
									<Icon name="icon_41" class="opacity-70 w-3.5 h-3.5" />
									{formatTime(leg.billsec)}
								</div>
							</div>

							{#if leg.filename && leg.filename !== 'none' && parentCall.recordings_count > 1}
								<div class="flex items-center">
									{#if settings.enableSTT && leg.transcript}
										<button 
											class="cursor-pointer flex items-center justify-center w-7 h-7 rounded-l-lg shrink-0 transition-all shadow-sm relative border-r-0 z-0 hover:z-20 focus:z-20 {activeAudioCall?.id === leg.id ? 'bg-teal-500 text-white border-transparent' : 'bg-transparent border border-blue-400/60 dark:border-blue-700 text-blue-500 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/30'}" 
											aria-label={t('playAudio')}
											use:tooltip={{ text: t('playAudio'), position: 'top' }}
											onclick={(e) => { e.stopPropagation(); playAudio(leg, false); }}
										>
											{#if activeAudioCall?.id === leg.id && globalAudioPlaying}
												<Icon name="icon_31" class="drop-shadow-sm w-3.5 h-3.5" />
											{:else if activeAudioCall?.id === leg.id}
												<Icon name="icon_32" class="translate-x-[0.5px] drop-shadow-sm w-3.5 h-3.5" />
											{:else}
												<Icon name="icon_33" class="translate-x-[0.5px] w-3.5 h-3.5" />
											{/if}
										</button>
										<button 
											class="cursor-pointer flex items-center justify-center w-7 h-7 rounded-r-lg shrink-0 transition-all shadow-sm bg-transparent border border-teal-400/60 dark:border-teal-700 text-teal-500 dark:text-teal-400 hover:bg-teal-50 dark:hover:bg-teal-900/30 z-10 hover:z-20 focus:z-20 relative" 
											aria-label={t('playWithTranscript') || 'Play STT'}
											use:tooltip={{ text: t('playWithTranscript'), position: 'top' }}
											onclick={(e) => { e.stopPropagation(); playAudio(leg, true); }}
										>
											<Icon name="icon_74" class="w-3.5 h-3.5" />
										</button>
									{:else}
										<button 
											class="cursor-pointer flex items-center justify-center w-7 h-7 rounded-lg shrink-0 transition-all shadow-sm {activeAudioCall?.id === leg.id ? 'bg-teal-500 text-white border-transparent' : 'bg-transparent border border-blue-400/60 dark:border-blue-700 text-blue-500 dark:text-blue-400 hover:bg-blue-50 dark:hover:bg-blue-900/30'}" 
											aria-label={t('playAudio')}
											use:tooltip={{ text: t('playAudio'), position: 'top' }}
											onclick={(e) => { e.stopPropagation(); playAudio(leg, false); }}
										>
											{#if activeAudioCall?.id === leg.id && globalAudioPlaying}
												<Icon name="icon_31" class="drop-shadow-sm w-3.5 h-3.5" />
											{:else if activeAudioCall?.id === leg.id}
												<Icon name="icon_32" class="translate-x-[0.5px] drop-shadow-sm w-3.5 h-3.5" />
											{:else}
												<Icon name="icon_33" class="translate-x-[0.5px] w-3.5 h-3.5" />
											{/if}
										</button>
									{/if}
								</div>
							{/if}
							{#if leg.disposition.includes('ANSWERED') && leg.dstchannel}
								<span class="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-wider font-bold px-2.5 py-1 rounded-full border bg-green-50 border-green-200 text-green-700 dark:bg-green-900/30 dark:border-green-900/30 dark:text-green-400 cursor-default">
									<Icon name="icon_42" class="-mt-[1px] w-3 h-3" />
									<span class="mt-[1px]">{translateDisposition(leg.disposition)}</span>
								</span>
							{:else if leg.disposition.includes('ANSWERED') && !leg.dstchannel}
								<span class="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-wider font-bold px-2.5 py-1 rounded-full border bg-blue-50 border-blue-200 text-blue-700 dark:bg-blue-900/30 dark:border-blue-900/30 dark:text-blue-400 cursor-default">
									<Icon name="icon_73" class="-mt-[1px] w-3 h-3" />
									<span class="mt-[1px]">{translateDisposition('AUTOANSWER')}</span>
								</span>
							{:else if leg.disposition.includes('NO ANSWER')}
								<span class="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-wider font-bold px-2.5 py-1 rounded-full border bg-slate-50 border-slate-200 text-slate-600 dark:bg-slate-800 dark:border-slate-700 dark:text-slate-400 cursor-default">
									<Icon name="icon_43" class="-mt-[1px] w-3 h-3" />
									<span class="mt-[1px]">{translateDisposition(leg.disposition)}</span>
								</span>
							{:else if leg.disposition.includes('BUSY')}
								<span class="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-wider font-bold px-2.5 py-1 rounded-full border bg-amber-50 border-amber-200 text-amber-700 dark:bg-amber-900/30 dark:border-amber-900/30 dark:text-amber-400 cursor-default">
									<Icon name="icon_44" class="-mt-[1px] w-3 h-3" />
									<span class="mt-[1px]">{translateDisposition(leg.disposition)}</span>
								</span>
							{:else}
								<span class="inline-flex items-center gap-1.5 text-[10px] uppercase tracking-wider font-bold px-2.5 py-1 rounded-full border bg-red-50 border-red-200 text-red-700 dark:bg-red-900/30 dark:border-red-900/30 dark:text-red-400 cursor-default">
									<Icon name="icon_45" class="-mt-[1px] w-3 h-3" />
									<span class="mt-[1px]">{translateDisposition(leg.disposition)}</span>
								</span>
							{/if}
						</div>
						
					</div>
				{/snippet}
	</table>
</div>
