import type { ButtonHTMLAttributes, ReactNode } from "react";

type IconButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
	label: string;
	icon: ReactNode;
	variant?: "secondary" | "danger" | "ghost";
};

export function IconButton({
	label,
	icon,
	variant = "ghost",
	className = "",
	...props
}: IconButtonProps) {
	return (
		<button
			className={`icon-btn btn-${variant} ${className}`}
			title={label}
			type="button"
			aria-label={label}
			{...props}
		>
			{icon}
		</button>
	);
}
