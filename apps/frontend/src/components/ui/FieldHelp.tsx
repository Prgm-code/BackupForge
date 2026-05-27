import { Info } from "lucide-react";

export function FieldHelp({ text }: { text: string }) {
	return (
		<button
			type="button"
			className="field-help"
			aria-label="Field help"
			onClick={(event) => event.preventDefault()}
		>
			<Info size={14} aria-hidden="true" />
			<span className="field-help-tooltip" role="tooltip">
				{text}
			</span>
		</button>
	);
}
