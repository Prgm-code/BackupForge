import { useState } from "react";
import type { Project } from "../lib/api/types";
import { Button } from "./ui/Button";
import { FormField } from "./ui/FormField";
import { TextInput } from "./ui/TextInput";

export function ProjectForm({
	project,
	onSubmit,
	onCancel,
}: {
	project?: Project | null;
	onSubmit: (payload: { Name: string }) => Promise<void> | void;
	onCancel?: () => void;
}) {
	const [name, setName] = useState(project?.Name ?? "");
	const [error, setError] = useState("");

	async function submit(event: React.FormEvent) {
		event.preventDefault();
		if (!name.trim()) {
			setError("Project name is required");
			return;
		}
		setError("");
		await onSubmit({ Name: name.trim() });
		setName("");
	}

	return (
		<form className="form-grid" onSubmit={submit}>
			<FormField label="Name" error={error}>
				<TextInput
					value={name}
					onChange={(event) => setName(event.target.value)}
					placeholder="Production Convex"
				/>
			</FormField>
			<div className="actions">
				{onCancel ? <Button onClick={onCancel}>Cancel</Button> : null}
				<Button variant="primary" type="submit">
					{project ? "Save project" : "Create project"}
				</Button>
			</div>
		</form>
	);
}
