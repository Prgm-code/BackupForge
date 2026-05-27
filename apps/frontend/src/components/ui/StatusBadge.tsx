import type { BackupJobStatus } from "../../lib/api/types";
import { titleCase } from "../../lib/format";
import { statusTone } from "../../lib/status";

export function StatusBadge({ status }: { status: BackupJobStatus | string }) {
	return (
		<span className={`status-badge status-${statusTone(status)}`}>
			{titleCase(status)}
		</span>
	);
}
