import type { ButtonHTMLAttributes, ReactNode } from "react";

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
	variant?: "primary" | "secondary" | "danger" | "ghost";
	icon?: ReactNode;
};

export function Button({
	className = "",
	variant = "secondary",
	icon,
	children,
	...props
}: ButtonProps) {
	return (
		<button
			className={`btn btn-${variant} ${className}`}
			type="button"
			{...props}
		>
			{icon}
			{children ? <span>{children}</span> : null}
		</button>
	);
}
