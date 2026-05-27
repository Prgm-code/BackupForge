import { Eye, EyeOff } from "lucide-react";
import { type InputHTMLAttributes, useState } from "react";

export function PasswordInput(props: InputHTMLAttributes<HTMLInputElement>) {
	const [visible, setVisible] = useState(false);
	const label = visible ? "Hide password" : "Show password";

	return (
		<div className="password-input-wrap">
			<input
				{...props}
				className={`input password-input ${props.className ?? ""}`}
				type={visible ? "text" : "password"}
			/>
			<button
				type="button"
				className="password-toggle"
				aria-label={label}
				title={label}
				onClick={() => setVisible((current) => !current)}
			>
				{visible ? <EyeOff size={16} /> : <Eye size={16} />}
			</button>
		</div>
	);
}
