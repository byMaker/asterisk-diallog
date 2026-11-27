export interface CallRecord {
	id: number;
	calldate: string;
	clid: string;
	src: string;
	dst: string;
	dcontext: string;
	channel: string;
	dstchannel: string;
	lastapp: string;
	lastdata: string;
	duration: number;
	billsec: number;
	disposition: string;
	amaflags: number;
	accountcode: string;
	uniqueid: string;
	userfield: string;
	filename: string;
	remoteip: string;
	comment: string;
	hidden_filename?: string;
	min_size_limit?: number;
	legs_count?: number;
	recordings_count?: number;
	unique_dst_count?: number;
	business_status?: string;
	transcript?: string;
	linkedid?: string;
	expanded?: boolean;
	legs?: CallRecord[];
	loading_legs?: boolean;
}

export interface CallSummary {
	answered_count: number;
	auto_answer_count: number;
	no_answer_count: number;
	busy_count: number;
	failed_count: number;
	total_talk_time: number;
}

export interface SearchPreset {
	id: string;
	name: string;
	src: string;
	dst: string;
	disposition: string;
	search: string;
	srcDstOp?: 'and' | 'or';
}
