export type Toast = {
	id: string;
	message: string;
	tone?: "success" | "error" | "info";
};

export function ToastHost({ toasts }: { toasts: Toast[] }) {
	return (
		<div className="toast-host" aria-live="polite">
			{toasts.map((toast) => (
				<div className={`toast toast-${toast.tone ?? "info"}`} key={toast.id}>
					{toast.message}
				</div>
			))}
		</div>
	);
}
