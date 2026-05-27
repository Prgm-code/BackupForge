import type { SelectHTMLAttributes } from "react";

export function SelectInput(props: SelectHTMLAttributes<HTMLSelectElement>) {
	return <select {...props} className={`input ${props.className ?? ""}`} />;
}
