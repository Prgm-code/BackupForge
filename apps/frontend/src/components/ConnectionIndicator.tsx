import { Wifi, WifiOff } from "lucide-react";
import { formatDate } from "../lib/format";

export function ConnectionIndicator({
	realtime,
}: {
	realtime: {
		connected: boolean;
		lastEventAt: string | null;
		lastErrorAt: string | null;
	};
}) {
	const { connected, lastEventAt, lastErrorAt } = realtime;
	const message = connected
		? `Live event stream connected.${lastEventAt ? ` Last event ${formatDate(lastEventAt)}.` : ""}`
		: `Live event stream is disconnected.${lastErrorAt ? ` Last error ${formatDate(lastErrorAt)}.` : ""} REST actions still work.`;

	return (
		<button
			type="button"
			className={`connection connection-with-tooltip ${connected ? "connection-on" : "connection-off"}`}
			aria-label={message}
		>
			{connected ? <Wifi size={15} /> : <WifiOff size={15} />}
			<span>{connected ? "Live" : "Offline"}</span>
			<span className="connection-tooltip" role="tooltip">
				{message}
			</span>
		</button>
	);
}
