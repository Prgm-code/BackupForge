import type { BackupJob, BackupJobStatus } from "../lib/api/types";
import { formatDate, titleCase } from "../lib/format";
import { StatusBadge } from "./ui/StatusBadge";

const steps: BackupJobStatus[] = [
	"queued",
	"claimed",
	"preparing",
	"exporting",
	"uploading",
	"verifying",
	"completed",
];

export function BackupStatusTimeline({ job }: { job: BackupJob }) {
	const currentIndex = steps.indexOf(job.Status);
	return (
		<div className="timeline">
			<div className="timeline-steps">
				{steps.map((step, index) => (
					<div
						className={`timeline-step ${index <= currentIndex ? "done" : ""}`}
						key={step}
					>
						<span className="timeline-dot" />
						<span>{titleCase(step)}</span>
					</div>
				))}
			</div>
			{job.Status === "failed" ||
			job.Status === "cancelled" ||
			job.Status === "expired" ? (
				<StatusBadge status={job.Status} />
			) : null}
			<div className="metadata-grid">
				<span>Created {formatDate(job.CreatedAt)}</span>
				<span>Started {formatDate(job.StartedAt)}</span>
				<span>Finished {formatDate(job.FinishedAt)}</span>
			</div>
		</div>
	);
}
