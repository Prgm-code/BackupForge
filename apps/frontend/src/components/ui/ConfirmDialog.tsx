import { AlertTriangle } from "lucide-react";
import { Button } from "./Button";

export function ConfirmDialog({
	open,
	title,
	message,
	onCancel,
	onConfirm,
}: {
	open: boolean;
	title: string;
	message: string;
	onCancel: () => void;
	onConfirm: () => void;
}) {
	if (!open) {
		return null;
	}
	return (
		<div className="modal-backdrop">
			<div
				className="modal"
				role="dialog"
				aria-modal="true"
				aria-labelledby="confirm-title"
			>
				<div className="modal-title">
					<AlertTriangle size={18} />
					<h2 id="confirm-title">{title}</h2>
				</div>
				<p>{message}</p>
				<div className="actions">
					<Button onClick={onCancel}>Cancel</Button>
					<Button variant="danger" onClick={onConfirm}>
						Delete
					</Button>
				</div>
			</div>
		</div>
	);
}
