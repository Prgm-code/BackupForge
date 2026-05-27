import { cloneElement, isValidElement, type ReactElement, useId } from "react";
import { FieldHelp } from "./FieldHelp";

export function FormField({
	label,
	helpText,
	error,
	children,
}: {
	label: string;
	helpText?: string;
	error?: string;
	children: ReactElement<{ id?: string }>;
}) {
	const generatedId = useId();
	const childId = children.props.id ?? generatedId;
	return (
		<div className="field">
			<div className="field-label-row">
				<label className="field-label" htmlFor={childId}>
					{label}
				</label>
				{helpText ? <FieldHelp text={helpText} /> : null}
			</div>
			{isValidElement(children)
				? cloneElement(children, { id: childId })
				: children}
			{error ? <span className="field-error">{error}</span> : null}
		</div>
	);
}
