export type Locale = 'en' | 'ru';
export type PreferenceLocale = Locale | 'system';

import { browser } from '$app/environment';

export const dictionaries = {
	en: {
		// Navigation & Actions
		records: 'Log',
		analytics: 'Analytics',
		refreshData: 'Refresh Data',
		exportCsv: 'Export CSV (without aggregation)',
		exportData: 'Export Data',
		exportFilteredData: 'Export Filtered Data',
		exportAllData: 'Export All Data',
		settings: 'Settings',
		search: 'Search',
		reset: 'Reset',

		// Filters
		dateRange: 'Date Range',
		fromDate: 'From Date',
		toDate: 'To Date',
		source: 'Source',
		destination: 'Destination',
		disposition: 'Disposition',
		allStatuses: 'All Statuses',
		additionalDetails: 'Context, App, IP, Notes',
		opAnd: 'AND',
		opOr: 'OR',
		toggleLogic: 'Toggle Search Logic (AND/OR)',

		// Date Presets
		datePresets: 'Date Presets',
		presetToday: 'Today',
		presetYesterday: 'Yesterday',
		preset7Days: '7 days',
		preset10Days: '10 days',
		preset30Days: '30 days',
		presetThisWeek: 'This week',
		presetLastWeek: 'Last week',
		presetThisMonth: 'This month',
		presetLastMonth: 'Last month',
		presetThisYear: 'This year',
		presetLastYear: 'Last year',
		clearDate: 'Clear',

		// Dispositions
		answered: 'Answered',
		autoAnswer: 'Auto-Answer',
		noAnswer: 'No Answer',
		busy: 'Busy',
		failed: 'Failed',

		// About
		aboutApp: 'About',
		aboutSubtitle: 'Modern Asterisk CDR Viewer',
		aboutReimagining: 'This project is a modern reimagining of the classic Asterisk-CDR-Viewer-Mod.',
		aboutIdeaText: 'The idea for this project was born out of necessity. The original viewer hasn\'t received updates in a long time, yet its core functionality remains incredibly relevant and highly demanded by system administrators today. I decided to bring this essential tool into the modern web era.',
		githubRepo: 'GitHub Repository',
		originalRepo: 'Original Repository',
		viewLicense: 'View License',
		licenseTitle: 'AGPLv3 License',
		close: 'Close',

		// Table Headers
		date: 'Date',
		time: 'Time',
		src: 'Source',
		dst: 'Destination',
		dispos: 'Status',
		duration: 'Duration',
		remoteIp: 'IP',
		audio: 'Audio',
		notes: 'Notes',
		delete: 'Delete',

		// Table Empty State
		noCallsFound: 'No records found for the applied filter.',

		// Analytics
		analyticsDashboard: 'Analytics Dashboard',
		zoomHint: 'Use mouse to zoom and pan charts',
		resetZoomBtn: 'Reset Zoom',
		resetZoomTooltip: 'Reset charts to original scale',
		groupingLabel: 'Group by:',
		groupByDay: 'Day',
		groupByHour: 'Hour',
		groupByWeek: 'Week',
		groupByMonth: 'Month',
		groupByYear: 'Year',
		callVolumeAndSuccess: 'Call Volume & Success',
		overallDispositions: 'Overall Dispositions',
		averageCallDuration: 'Average Call Duration (ACD)',
		peakConcurrentCalls: 'Peak Concurrent Calls',
		topActiveExtensions: 'Top 10 Active Extensions (Sources)',
		topMostDialed: 'Top 10 Most Dialed (Destinations)',
		loadingData: 'Loading...',
		noData: 'No data',
		incomingChannel: 'Incoming channel: ',
		outgoingChannel: 'Outgoing channel: ',
		noDataAvailable: 'No data available for the selected filters.',
		totalCalls: 'Total Calls',
		avgTalkTime: 'Average Talk Time (sec)',
		avgTotalTime: 'Avg / Total Time',
		totalTalkTimeTooltip: 'Total Talk Time',
		showing: 'Showing',
		of: 'of',
		statAns: 'Ans',
		statAutoAns: 'Auto',
		statNoA: 'NoA',
		statBsy: 'Bsy',
		statFld: 'Fld',
		statTotal: 'TOTAL',
		statAsr: 'ASR',

		// Formatting
		timeYear: 'y',
		timeDay: 'd',
		timeHour: 'h',
		timeMin: 'm',
		timeSec: 's',

		// Table Columns
		colDate: 'Date',
		uniqueDestinations: 'Unique Destinations',
		colStatus: 'Status',
		colSource: 'Source',
		colDest: 'Dest',
		colContext: 'Context',
		colWait: 'Wait',
		callDuration: 'Call Duration',
		searchHelp: 'Search Help',
		managePresets: 'Manage Presets',
		presetsLimitReached: 'Maximum 10 presets reached',
		presetAlreadyExists: 'Preset with this name already exists',
		clearFilters: 'Clear Filters',
		playAudio: 'Play Audio',
		prevPage: 'Previous Page',
		nextPage: 'Next Page',
		toggleTheme: 'Toggle Theme',
		gridLayout: 'Grid Layout',
		singleColumnLayout: 'Single Column Layout',
		closeToast: 'Close toast',
		clear: 'Clear',
		edit: 'Edit',
		addComment: 'Add Comment',
		mute: 'Mute',
		unmute: 'Unmute',
		colApp: 'App',
		colInChannel: 'In Channel',
		colOutChannel: 'Out Channel',
		colDetails: 'Info',
		colIp: 'IP',
		colAudio: 'Audio',
		colNotes: 'Notes',
		colDelete: 'Delete',

		// Call Legs
		legQueue: 'Queue',
		legDial: 'Dial',
		legPlayback: 'Playback',
		legHangup: 'Hangup',
		legSystem: 'System',

		// Empty Destination Placeholders
		destDial: 'Subscriber',
		destIVR: 'Voice Menu',
		destQueue: 'Queue',
		destHangup: 'Hangup',
		destVoicemail: 'Voicemail',
		destRecord: 'Recording',
		destSystem: 'System',
		colAction: 'Action',
		colChannels: 'Channels',
		steps: 'events',
		channelIn: 'In',
		channelOut: 'Out',

		// Technical Details
		techStart: 'Start',
		techAnswer: 'Answer',
		techEnd: 'End',
		techApp: 'App',
		techAppData: 'App Data',
		techSourceChannel: 'Source Channel',
		techDestChannel: 'Dest Channel',
		techUniqueId: 'Unique ID',
		techLinkedId: 'Linked ID',
		techAccountCode: 'Account Code',
		techPeerAccount: 'Peer Account',
		techAmaFlags: 'AMA Flags',
		techUserfield: 'User Field',
		techRemoteIp: 'Remote IP',
		techFilename: 'Recording File',

		// Chart Info Tooltips
		infoVolume: 'Shows the total number of calls grouped by hour or day. Colors indicate call status: Answered (Green), No Answer (Yellow), Busy (Blue), and Failed (Red). Useful for spotting understaffing or connection issues.',
		infoDispo: 'Displays the exact ratio of all call statuses over the selected timeframe. A quick way to determine your Answer Seizure Ratio (ASR) and overall PBX health.',
		infoAcd: 'Shows the average talk time of Answered calls. A sudden drop might indicate dropped calls or bad connections, while a steady increase might indicate longer support times.',
		infoConcurrent: 'Indicates the maximum number of simultaneous calls that were active at the same time. Crucial for capacity planning and preventing SIP trunk limits from rejecting calls.',
		infoSources: 'Identifies the most active callers (extensions or external numbers) by total volume of calls made.',
		infoDest: 'Identifies the most frequently dialed destinations. This could be popular external numbers or highly active inbound queues.',

		// Settings
		preferences: 'Preferences',
		general: 'General',
		appearance: 'Appearance',
		presets: 'Presets',
		theme: 'Theme',
		system: 'System',
		light: 'Light',
		dark: 'Dark',
		language: 'Language',
		systemDefault: 'System Default',
		english: 'English',
		russian: 'Русский',
		settingsDesc: 'Customize your dashboard appearance and data presentation.',
		dateFormat: 'Date Format',
		convertTimezone: 'Convert to Local Timezone',
		serverTimezone: 'Logs recorded in timezone',
		localTimezone: 'Your Local Timezone',
		convertTzDesc: 'Convert Asterisk server time to your browser\'s local timezone for display, filters, and analytics. Turn off to view and search in raw server time.',
		displayOptions: 'Display Options',
		complexCallAudio: 'Audio inside (expand)',
		callDetails: 'Call details',
		showTechDetails: 'Show Tech Details',
		showTechDetailsDesc: 'Display Asterisk contexts, detailed call channels, and server IPs in the table.',
		enableSTT: 'Display STT (Transcript)',
		enableSTTDesc: 'Show recognized call transcript text when available in the database.',
		allowRecordDeletion: 'Allow Record Deletion',
		allowDelDesc: 'Enable the ability to permanently delete call records and audio.',
		hideDuplicates: 'Hide Duplicates',
		hideDupDesc: 'Removes completely identical entries from the table, which sometimes occur due to how Asterisk generates CDRs during complex routings. This helps prevent visual clutter.',
		editPreset: 'Edit Preset',
		createPreset: 'Create Preset',
		presetName: 'Preset Name (e.g. Failed Support Calls)',
		addPreset: 'Add Preset',
		updatePreset: 'Update Preset',
		cancelEdit: 'Cancel Edit',
		savedPresets: 'Saved Presets',
		noPresetsSaved: 'No presets saved yet.',

		callAggregationTab: 'Call Aggregation',
		aggTabDescTitle: 'How Aggregation Works',
		aggTabDescBody: 'Call Aggregation groups related call legs into a single, unified history. Transfers, forwards, and dial attempts are collapsed together based on their shared LinkedID. This makes your call history cleaner and easier to understand. Note: This feature is currently experimental.',

		groupLinkedCalls: 'Group Linked Calls (Experimental)',
		groupLinkedCallsDesc: 'Groups related call legs, such as transfers and forwards, into a single unified history based on their shared LinkedID. Searching will return the entire unified call if any single leg matches your query. Note: This feature is experimental.',
		aggregationActiveIndicator: 'Aggregation',

		// Delete Modal
		confirmDeletion: 'Confirm Deletion',
		deleteWarning: 'Are you sure you want to delete this call record?',
		deleteFileAlso: 'Also delete the associated audio file',
		smallFileWarning: 'The file does not meet the display conditions (size is less than {size} bytes)',
		associatedFile: 'Associated File',
		cancel: 'Cancel',

		// DB Stats
		dbStats: 'Database',
		totalRecords: 'Total Records',
		firstCallDate: 'First Call',
		lastCallDate: 'Last Call',
		audioRecords: 'Audio Recordings',
		totalTalkTimeStats: 'Total Talk Time (approximate)',
		totalTalkTimeDesc: 'Takes the maximum duration from the legs of an aggregated call',
		globalDateLimitTitle: 'History Limit',
		globalDateLimitDesc: 'Limit all data in the application starting from the specified date (older calls will be hidden)',
		filteredRecordsWillShow: 'Records will be shown:',
		failedToLoadStats: 'Failed to load statistics.',

		// Popovers
		searchHelpTitle: 'Search Syntax Guide',
		searchHelpAppliesTo: 'Wildcards (* and ?) apply to "Source" and "Destination" fields (including their channels).',
		searchHelpExact: '10 — Exact match (only "10")',
		searchHelpAny: '*10* — Contains "10" anywhere',
		searchHelpStarts: '10* — Starts with "10"',
		searchHelpEnds: '*10 — Ends with "10"',
		searchHelpOne: '10? — Exactly 1 char after (e.g. 105)',
		searchHelpTwo: '10?? — Exactly 2 chars after (e.g. 1055)',
		searchHelpLogicTitle: 'AND / OR Logic',
		searchHelpLogicAnd: 'AND — Call must match BOTH Source and Destination.',
		searchHelpLogicOr: 'OR — Call must match either Source or Destination.',
		searchHelpNegationTitle: 'Exclusion (!)',
		searchHelpNegation: '!100 — Exclude matching calls (works in all fields)',
		addNote: 'Add a note...',
		save: 'Save',
		saved: 'Saved!',
		technicalDetails: 'Technical Details',

		// Toasts
		settingsSaved: 'Settings saved successfully',
		presetReq: 'Preset name is required',
		presetUpdated: 'Preset updated',
		presetCreated: 'Preset created',
		noteSaved: 'Note saved successfully',
		commentSaved: 'Note saved',
		recordDeleted: 'Record deleted successfully',

		// Errors
		errorLoadingData: 'Error loading data: ',
		errorDeleting: 'Error deleting: ',
		audioNotFound: 'Audio file not found',
		err_file_not_found: 'Audio file not found or has been deleted.',
		err_no_permission: 'no permission to delete audio file',
		err_delete_failed: 'failed to delete audio file',
		err_ws_reconnecting: 'Connection lost. Reconnecting...',
		err_recording_not_found: 'Recording not found or deleted',
		errSelectDate: 'Please select a date',
		audioNetworkError: 'Network error while checking audio',
		noRecordsWarning: 'No records found for the given criteria',
		audioError: 'Audio file not found or cannot be played',
		selectOption: 'Select option',

		// Audio Player
		downloadAudio: 'Download Audio',
		closePlayer: 'Close Player',
		showSTT: 'Show STT',
		hideSTT: 'Hide STT',
		playWithTranscript: 'Play with Transcript',
	},
	ru: {
		// Navigation & Actions
		records: 'Журнал',
		analytics: 'Аналитика',
		refreshData: 'Обновить данные',
		exportCsv: 'Экспорт CSV (без агрегации)',
		exportData: 'Экспорт данных',
		exportFilteredData: 'Экспорт с фильтрами',
		exportAllData: 'Экспорт всех данных',
		settings: 'Настройки',
		search: 'Поиск',
		reset: 'Сбросить',

		// Filters
		dateRange: 'Период',
		fromDate: 'С даты',
		toDate: 'По дату',
		source: 'Откуда',
		destination: 'Куда',
		disposition: 'Статус',
		allStatuses: 'Все статусы',
		additionalDetails: 'Контекст, Приложение, IP и Заметки',
		opAnd: 'И',
		opOr: 'ИЛИ',
		toggleLogic: 'Переключить логику поиска (И/ИЛИ)',

		// Date Presets
		datePresets: 'Шаблоны дат',
		presetToday: 'Сегодня',
		presetYesterday: 'Вчера',
		preset7Days: '7 дней',
		preset10Days: '10 дней',
		preset30Days: '30 дней',
		presetThisWeek: 'Текущая неделя',
		presetLastWeek: 'Прошлая неделя',
		presetThisMonth: 'Текущий месяц',
		presetLastMonth: 'Прошлый месяц',
		presetThisYear: 'Текущий год',
		presetLastYear: 'Прошлый год',
		clearDate: 'Очистить',

		// Dispositions
		answered: 'Отвечен',
		autoAnswer: 'Автоответ',
		noAnswer: 'Нет ответа',
		busy: 'Занято',
		failed: 'Ошибка',

		// About
		aboutApp: 'О приложении',
		aboutSubtitle: 'Современный просмотрщик Asterisk CDR',
		aboutReimagining: 'Этот проект — современное переосмысление классического Asterisk-CDR-Viewer-Mod.',
		aboutIdeaText: 'Идея этого проекта родилась из практической необходимости. Оригинальный просмотрщик давно не обновлялся, но его базовый функционал по-прежнему крайне актуален и востребован системными администраторами. Я решил перенести этот незаменимый инструмент в эпоху современного веба.',
		githubRepo: 'Репозиторий GitHub',
		originalRepo: 'Оригинальный репозиторий',
		viewLicense: 'Лицензия',
		licenseTitle: 'Лицензия AGPLv3',
		close: 'Закрыть',

		// Table Headers
		date: 'Дата',
		time: 'Время',
		src: 'Откуда',
		dst: 'Куда',
		dispos: 'Статус',
		duration: 'Длит-ть',
		remoteIp: 'IP',
		audio: 'Аудио',
		notes: 'Заметки',
		delete: 'Удалить',

		// Table Empty State
		noCallsFound: 'По заданному фильтру записей не найдено.',

		// Analytics
		analyticsDashboard: 'Дашборд Аналитики',
		zoomHint: 'Используйте мышь для зума и скролла графиков',
		resetZoomBtn: 'Сбросить масштаб',
		resetZoomTooltip: 'Вернуть графики к исходному размеру',
		groupingLabel: 'Группировка:',
		groupByHour: 'Час',
		groupByDay: 'День',
		groupByWeek: 'Неделя',
		groupByMonth: 'Месяц',
		groupByYear: 'Год',
		callVolumeAndSuccess: 'Объем звонков и успешность',
		overallDispositions: 'Общая статистика статусов',
		averageCallDuration: 'Средняя длительность (ACD)',
		peakConcurrentCalls: 'Пик одновременных звонков',
		topActiveExtensions: 'Топ 10 активных источников',
		topMostDialed: 'Топ 10 популярных направлений',
		loadingData: 'Загрузка...',
		noData: 'Нет данных',
		incomingChannel: 'Входящий канал: ',
		outgoingChannel: 'Исходящий канал: ',
		noDataAvailable: 'Нет данных по выбранным фильтрам.',
		totalCalls: 'Всего звонков',
		avgTalkTime: 'Ср. время разговора (сек)',
		avgTotalTime: 'Средн. / Общее время',
		totalTalkTimeTooltip: 'Общее время разговора',
		showing: 'Показано',
		of: 'из',
		statAns: 'Отв',
		statAutoAns: 'Авт',
		statNoA: 'Нет',
		statBsy: 'Зан',
		statFld: 'Ошб',
		statTotal: 'ВСЕГО',
		statAsr: 'ASR',

		// Formatting
		timeYear: 'г',
		timeDay: 'д',
		timeHour: 'ч',
		timeMin: 'м',
		timeSec: 'с',

		// Table Columns
		colDate: 'Дата',
		uniqueDestinations: 'Уникальных назначений',
		colStatus: 'Статус',
		colSource: 'Источник',
		colDest: 'Назначение',
		colContext: 'Контекст',
		colWait: 'Ожидание',
		callDuration: 'Длительность звонка',
		searchHelp: 'Справка по поиску',
		managePresets: 'Управление фильтрами',
		presetsLimitReached: 'Достигнут лимит в 10 пресетов',
		presetAlreadyExists: 'Пресет с таким именем уже существует',
		clearFilters: 'Очистить фильтры',
		playAudio: 'Воспроизвести аудио',
		prevPage: 'Предыдущая страница',
		nextPage: 'Следующая страница',
		toggleTheme: 'Переключить тему',
		gridLayout: 'Вид сеткой',
		singleColumnLayout: 'Вид одной колонкой',
		closeToast: 'Закрыть уведомление',
		clear: 'Очистить',
		edit: 'Изменить',
		addComment: 'Добавить комментарий',
		mute: 'Выключить звук',
		unmute: 'Включить звук',
		colApp: 'Приложение',
		colInChannel: 'Вх. Канал',
		colOutChannel: 'Исх. Канал',
		colDetails: 'Детали',
		callDetails: 'Детали звонка',
		colIp: 'IP',
		colAudio: 'Аудио',
		colNotes: 'Заметки',
		colDelete: 'Удалить',

		// Call Legs
		legQueue: 'Очередь',
		legDial: 'Звонок',
		legPlayback: 'Аудио (IVR)',
		legHangup: 'Завершение',
		legSystem: 'Система',

		// Empty Destination Placeholders
		destDial: 'Абонент',
		destIVR: 'Голосовое меню',
		destQueue: 'Очередь',
		destHangup: 'Завершение',
		destVoicemail: 'Автоответчик',
		destRecord: 'Запись разговора',
		destSystem: 'Обработка (Система)',
		colAction: 'Действие',
		colChannels: 'Каналы',
		steps: 'событий',
		channelIn: 'Вх',
		channelOut: 'Исх',

		// Technical Details
		techStart: 'Начало',
		techAnswer: 'Ответ',
		techEnd: 'Конец',
		techApp: 'Приложение (App)',
		techAppData: 'Данные приложения',
		techSourceChannel: 'Канал источника',
		techDestChannel: 'Канал назначения',
		techUniqueId: 'Unique ID',
		techLinkedId: 'Linked ID',
		techAccountCode: 'Account Code',
		techPeerAccount: 'Peer Account',
		techAmaFlags: 'AMA Flags',
		techUserfield: 'Польз. поле (User Field)',
		techRemoteIp: 'Удаленный IP',
		techFilename: 'Файл записи',

		// Chart Info Tooltips
		infoVolume: 'Показывает общее количество звонков по часам или дням. Цвета указывают на статус: Отвечен (Зеленый), Нет ответа (Желтый), Занято (Синий) и Ошибка (Красный). Полезно для выявления проблем со связью.',
		infoDispo: 'Отображает точное соотношение всех статусов вызовов за выбранный период. Быстрый способ определить ваш ASR (Answer Seizure Ratio) и общее здоровье PBX.',
		infoAcd: 'Показывает среднее время разговора (только для отвеченных). Внезапное падение может указывать на обрывы связи, а рост — на увеличение времени обслуживания.',
		infoConcurrent: 'Показывает максимальное количество одновременных разговоров. Критически важно для планирования емкости SIP-транков.',
		infoSources: 'Определяет самых активных абонентов (внутренние номера или внешние) по общему количеству исходящих звонков.',
		infoDest: 'Определяет самые частые направления звонков. Это могут быть популярные внешние номера или загруженные входящие очереди.',

		// Settings
		preferences: 'Настройки',
		general: 'Основные',
		appearance: 'Внешний вид',
		presets: 'Пресеты',
		theme: 'Тема',
		system: 'Системная',
		light: 'Светлая',
		dark: 'Темная',
		language: 'Язык',
		systemDefault: 'Системный',
		english: 'English',
		russian: 'Русский',
		settingsDesc: 'Настройте внешний вид и отображение данных дашборда.',
		dateFormat: 'Формат даты',
		convertTimezone: 'Конвертировать в локальное время',
		serverTimezone: 'Логи записаны в часовом поясе',
		localTimezone: 'Ваш локальный часовой пояс',
		convertTzDesc: 'Влияет на отображение времени в таблице, работу фильтров по датам и графики аналитики. Если включено — используется локальное время вашего браузера. Отключите, чтобы видеть и искать данные по серверному времени.',
		displayOptions: 'Отображение',
		complexCallAudio: 'Записи внутри (раскройте)',
		showTechDetails: 'Показывать доп. детали',
		showTechDetailsDesc: 'Отображать контексты Asterisk, названия каналов и IP адреса в таблице.',
		enableSTT: 'Отображать STT (Транскрипт)',
		enableSTTDesc: 'Показывать текст распознанного звонка, если он есть в БД.',
		allowRecordDeletion: 'Разрешить удаление',
		allowDelDesc: 'Включает возможность безвозвратно удалять записи звонков и аудиофайлы.',
		hideDuplicates: 'Скрыть дубликаты',
		hideDupDesc: 'Убирает из таблицы полностью идентичные записи, которые иногда возникают из-за особенностей генерации CDR в Asterisk при сложных маршрутизациях. Это помогает избежать визуального замусоривания.',
		editPreset: 'Редактировать пресет',
		createPreset: 'Создать пресет',
		presetName: 'Имя пресета (например, Пропущенные)',
		addPreset: 'Добавить пресет',
		updatePreset: 'Обновить пресет',
		cancelEdit: 'Отменить',
		savedPresets: 'Сохраненные пресеты',
		noPresetsSaved: 'Пресеты пока не сохранены.',

		callAggregationTab: 'Агрегация вызовов',
		aggTabDescTitle: 'Как это работает',
		aggTabDescBody: 'Агрегация вызовов объединяет связанные плечи звонка (Call Legs) в единую историю. Трансферы, переадресации и промежуточные попытки дозвона группируются вместе на основе общего идентификатора (LinkedID). Это делает историю звонков чище и понятнее. Важно: Функция находится в статусе экспериментальной.',

		groupLinkedCalls: 'Группировать сложные вызовы (Экспериментальная функция)',
		groupLinkedCallsDesc: 'Объединяет связанные плечи звонка (трансферы, переадресации) в единую историю по LinkedID. При поиске фильтры применяются ко всем участникам: если хотя бы одно плечо совпадает с запросом, будет показан весь звонок целиком. Важно: функция экспериментальная.',
		aggregationActiveIndicator: 'Агрегация',

		// Delete Modal
		confirmDeletion: 'Подтверждение',
		deleteWarning: 'Вы уверены, что хотите удалить эту запись звонка?',
		deleteFileAlso: 'Также удалить связанный аудиофайл',
		smallFileWarning: 'Файл не соответствует условиям отображения (имеет размер менее {size} байт)',
		associatedFile: 'Связанный файл',
		cancel: 'Отмена',

		// DB Stats
		dbStats: 'База данных',
		totalRecords: 'Всего записей',
		firstCallDate: 'Первый звонок',
		lastCallDate: 'Последний звонок',
		audioRecords: 'Аудиозаписей',
		totalTalkTimeStats: 'Суммарное время разговоров (примерное)',
		totalTalkTimeDesc: 'Берется максимальное время среди плечей агрегированного звонка',
		globalDateLimitTitle: 'Ограничение истории',
		globalDateLimitDesc: 'Ограничить все данные в приложении начиная с указанной даты (старые звонки будут скрыты)',
		filteredRecordsWillShow: 'Будет отображаться записей:',
		failedToLoadStats: 'Не удалось загрузить статистику.',

		// Popovers
		searchHelpTitle: 'Справка по поиску',
		searchHelpAppliesTo: 'Шаблоны (* и ?) работают для полей "Откуда" и "Куда" (включая их каналы).',
		searchHelpExact: '10 — Точное совпадение',
		searchHelpAny: '*10* — Содержит "10" где угодно',
		searchHelpStarts: '10* — Начинается с "10"',
		searchHelpEnds: '*10 — Заканчивается на "10"',
		searchHelpOne: '10? — Ровно 1 символ после (напр. 105)',
		searchHelpTwo: '10?? — Ровно 2 символа после (напр. 1055)',
		searchHelpLogicTitle: 'Логика И / ИЛИ',
		searchHelpLogicAnd: 'И — Звонок должен совпадать и по Откуда, и по Куда.',
		searchHelpLogicOr: 'ИЛИ — Звонок должен совпадать хотя бы по одному из полей.',
		searchHelpNegationTitle: 'Исключение (!)',
		searchHelpNegation: '!100 — Исключить совпадающие звонки (работает во всех полях поиска)',
		addNote: 'Добавить заметку...',
		save: 'Сохранить',
		saved: 'Сохранено!',
		technicalDetails: 'Технические детали',

		// Toasts
		settingsSaved: 'Настройки успешно сохранены',
		presetReq: 'Имя пресета обязательно',
		presetUpdated: 'Пресет обновлен',
		presetCreated: 'Пресет создан',
		noteSaved: 'Заметка успешно сохранена',
		commentSaved: 'Заметка сохранена',
		recordDeleted: 'Запись успешно удалена',

		// Errors
		errorLoadingData: 'Ошибка загрузки: ',
		errorDeleting: 'Ошибка удаления: ',
		audioNotFound: 'Аудиофайл не найден',
		err_file_not_found: 'Аудиофайл не найден или был удален.',
		err_no_permission: 'нет прав на удаление аудиофайла',
		err_delete_failed: 'не удалось удалить аудиофайл',
		err_ws_reconnecting: 'Связь потеряна. Переподключение...',
		err_recording_not_found: 'Запись не найдена или удалена',
		errSelectDate: 'Пожалуйста, выберите дату',
		audioNetworkError: 'Ошибка сети при проверке аудио',
		noRecordsWarning: 'По заданным критериям ничего не найдено',
		audioError: 'Аудиофайл не найден или не может быть воспроизведен',
		selectOption: 'Выберите опцию',

		// Audio Player
		downloadAudio: 'Скачать аудио',
		closePlayer: 'Закрыть плеер',
		showSTT: 'Показать текст',
		hideSTT: 'Скрыть текст',
		playWithTranscript: 'Воспроизвести с текстом',
	}
};

export type TranslationKey = keyof typeof dictionaries.en;

// Global state
let currentLocale = $state<Locale>('en');

import { settings } from './settings.svelte.ts';

export function initI18n() {
	if (!browser) return;

	const savedPref = settings.languagePref;
	if (savedPref && savedPref !== 'system') {
		currentLocale = savedPref as Locale;
	} else {
		// Detect system
		currentLocale = navigator.language.startsWith('ru') ? 'ru' : 'en';
	}
}

export function setLanguagePreference(pref: PreferenceLocale) {
	if (!browser) return;

	settings.languagePref = pref;
	if (pref === 'system') {
		currentLocale = navigator.language.startsWith('ru') ? 'ru' : 'en';
	} else {
		currentLocale = pref;
	}
}

export function getLanguagePreference(): PreferenceLocale {
	if (!browser) return 'system';
	return settings.languagePref;
}

export function t(key: TranslationKey): string {
	return dictionaries[currentLocale][key] || dictionaries.en[key] || key;
}
