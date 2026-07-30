export function formatCallerId(clid: string, src: string) {
	if (!clid) return '';
	let match = clid.match(/^"(.*?)"/);
	if (match && match[1] && match[1] !== src) {
		return match[1];
	}
	return '';
}
