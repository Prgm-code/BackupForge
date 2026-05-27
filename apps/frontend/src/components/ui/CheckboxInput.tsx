import type { InputHTMLAttributes } from "react";

export function CheckboxInput({
	className = "",
	...props
}: InputHTMLAttributes<HTMLInputElement>) {
	return (
		<input className={`checkbox ${className}`} type="checkbox" {...props} />
	);
}
