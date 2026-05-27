import type { ReactNode } from "react";

export function Table({
	children,
	className = "",
}: {
	children: ReactNode;
	className?: string;
}) {
	return (
		<div className={`table-wrap ${className}`}>
			<table className="data-table">{children}</table>
		</div>
	);
}
