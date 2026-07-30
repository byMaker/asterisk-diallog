export function formatChannel(channel: string) {
	if (!channel) return '-';
	const parts = channel.split('-');
	return parts[0];
}
