import { Plus } from "lucide-react";
import { useEffect, useState } from "react";
import type { Deployment, DeploymentKind, Project } from "../lib/api/types";
import { projectId, projectName } from "../lib/format";
import { Button } from "./ui/Button";
import { CheckboxInput } from "./ui/CheckboxInput";
import { FormField } from "./ui/FormField";
import { PasswordInput } from "./ui/PasswordInput";
import { SelectInput } from "./ui/SelectInput";
import { TextInput } from "./ui/TextInput";

type DeploymentPayload = {
	project_id: string;
	name: string;
	kind: DeploymentKind;
	convex_url?: string;
	convex_admin_key?: string;
	include_file_storage: boolean;
};

export function DeploymentForm({
	projects,
	deployment,
	onSubmit,
	onCreateProject,
	onCancel,
}: {
	projects: Project[];
	deployment?: Deployment | null;
	onSubmit: (payload: DeploymentPayload) => Promise<void> | void;
	onCreateProject?: (payload: { Name: string }) => Promise<Project>;
	onCancel?: () => void;
}) {
	const [project, setProject] = useState(
		deployment?.project_id ?? (projects[0] ? projectId(projects[0]) : ""),
	);
	const [name, setName] = useState(deployment?.name ?? "");
	const [kind, setKind] = useState<DeploymentKind>(
		deployment?.kind ?? "self_hosted",
	);
	const [convexUrl, setConvexUrl] = useState(deployment?.convex_url ?? "");
	const [adminKey, setAdminKey] = useState("");
	const [newProjectName, setNewProjectName] = useState("");
	const [creatingProject, setCreatingProject] = useState(false);
	const [showProjectCreate, setShowProjectCreate] = useState(
		projects.length === 0,
	);
	const [includeFiles, setIncludeFiles] = useState(
		deployment?.include_file_storage ?? false,
	);
	const [error, setError] = useState("");

	useEffect(() => {
		if (!deployment && !project && projects[0]) {
			setProject(projectId(projects[0]));
		}
	}, [deployment, project, projects]);

	useEffect(() => {
		if (!deployment) {
			return;
		}
		setProject(deployment.project_id);
		setName(deployment.name);
		setKind(deployment.kind);
		setConvexUrl(deployment.convex_url ?? "");
		setIncludeFiles(deployment.include_file_storage);
		setAdminKey("");
		setError("");
	}, [deployment]);

	async function createProject() {
		if (!onCreateProject) {
			return;
		}
		if (!newProjectName.trim()) {
			setError("Project name is required");
			return;
		}
		setCreatingProject(true);
		setError("");
		try {
			const createdProject = await onCreateProject({
				Name: newProjectName.trim(),
			});
			setProject(projectId(createdProject));
			setNewProjectName("");
			setShowProjectCreate(false);
		} finally {
			setCreatingProject(false);
		}
	}

	async function submit(event: React.FormEvent) {
		event.preventDefault();
		if (!project || !name.trim()) {
			setError("Project and deployment name are required");
			return;
		}
		if (convexUrl && !isUrlLike(convexUrl)) {
			setError("Convex URL must be a valid URL");
			return;
		}
		if (kind === "self_hosted" && !deployment && !adminKey.trim()) {
			setError("Convex admin key is required for self-hosted deployments");
			return;
		}
		setError("");
		await onSubmit({
			project_id: project,
			name: name.trim(),
			kind,
			convex_url: convexUrl.trim() || undefined,
			convex_admin_key: adminKey.trim() || undefined,
			include_file_storage: includeFiles,
		});
		setAdminKey("");
	}

	return (
		<form className="form-grid" onSubmit={submit}>
			{error ? <div className="notice notice-error">{error}</div> : null}
			<div className="field-group">
				<FormField label="Project">
					<SelectInput
						value={project}
						onChange={(event) => setProject(event.target.value)}
					>
						<option value="">Select project</option>
						{projects.map((item) => (
							<option key={projectId(item)} value={projectId(item)}>
								{projectName(item)}
							</option>
						))}
					</SelectInput>
				</FormField>
				{onCreateProject ? (
					<Button
						icon={<Plus size={15} />}
						onClick={() => setShowProjectCreate((current) => !current)}
					>
						New project
					</Button>
				) : null}
			</div>
			{showProjectCreate && onCreateProject ? (
				<div className="inline-create">
					<FormField label="New project name">
						<TextInput
							value={newProjectName}
							onChange={(event) => setNewProjectName(event.target.value)}
							placeholder="Production"
						/>
					</FormField>
					<Button onClick={createProject} disabled={creatingProject}>
						{creatingProject ? "Creating..." : "Create project"}
					</Button>
				</div>
			) : null}
			<FormField label="Name">
				<TextInput
					value={name}
					onChange={(event) => setName(event.target.value)}
					placeholder="Primary deployment"
				/>
			</FormField>
			<FormField label="Kind">
				<SelectInput
					value={kind}
					onChange={(event) => setKind(event.target.value as DeploymentKind)}
				>
					<option value="self_hosted">Self-hosted</option>
					<option value="convex_cloud">Convex Cloud</option>
				</SelectInput>
			</FormField>
			<FormField label="Convex URL">
				<TextInput
					type="url"
					name="backupforge-convex-url"
					value={convexUrl}
					onChange={(event) => setConvexUrl(event.target.value)}
					autoComplete="off"
					placeholder="https://convex.example.com"
					spellCheck={false}
				/>
			</FormField>
			<FormField label="Convex admin key">
				<PasswordInput
					name="backupforge-convex-admin-key"
					value={adminKey}
					onChange={(event) => setAdminKey(event.target.value)}
					autoComplete="new-password"
					placeholder={
						deployment ? "Leave blank to keep current" : "Write-only"
					}
				/>
			</FormField>
			<label className="check-row" htmlFor="deployment-include-files">
				<CheckboxInput
					id="deployment-include-files"
					checked={includeFiles}
					onChange={(event) => setIncludeFiles(event.target.checked)}
				/>
				<span>Include file storage</span>
			</label>
			<div className="actions">
				{onCancel ? <Button onClick={onCancel}>Cancel</Button> : null}
				<Button variant="primary" type="submit">
					{deployment ? "Save deployment" : "Create deployment"}
				</Button>
			</div>
		</form>
	);
}

function isUrlLike(value: string) {
	try {
		new URL(value);
		return true;
	} catch {
		return false;
	}
}
