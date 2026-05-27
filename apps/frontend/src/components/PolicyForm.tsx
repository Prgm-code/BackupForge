import { useState } from "react";
import type { BackupPolicy, CreatePolicyRequest } from "../lib/api/types";
import { Button } from "./ui/Button";
import { CheckboxInput } from "./ui/CheckboxInput";
import { FieldHelp } from "./ui/FieldHelp";
import { FormField } from "./ui/FormField";
import { SelectInput } from "./ui/SelectInput";
import { TextInput } from "./ui/TextInput";

type CronMode = "daily" | "weekly" | "monthly" | "interval" | "advanced";

type CronBuilderState = {
	mode: CronMode;
	minute: string;
	hour: string;
	weekday: string;
	monthDay: string;
	intervalHours: string;
};

const hours = Array.from({ length: 24 }, (_, value) => value);
const minutes = [0, 5, 10, 15, 20, 30, 45, 50, 55];
const weekDays = [
	["1", "Monday"],
	["2", "Tuesday"],
	["3", "Wednesday"],
	["4", "Thursday"],
	["5", "Friday"],
	["6", "Saturday"],
	["0", "Sunday"],
] as const;
const monthDays = Array.from({ length: 31 }, (_, index) => index + 1);
const intervalHours = [1, 2, 3, 4, 6, 8, 12];
const timezoneOptions = getTimezoneOptions();

export function PolicyForm({
	policy,
	onSubmit,
	onCancel,
}: {
	policy?: BackupPolicy | null;
	onSubmit: (payload: CreatePolicyRequest) => Promise<void> | void;
	onCancel?: () => void;
}) {
	const [cronExpr, setCronExpr] = useState(policy?.CronExpr ?? "0 2 * * *");
	const [cronMode, setCronMode] = useState<CronMode>(
		policy ? detectCronMode(policy.CronExpr) : "daily",
	);
	const [scheduleMinute, setScheduleMinute] = useState(
		String(readCronPart(policy?.CronExpr, 0) ?? "0"),
	);
	const [scheduleHour, setScheduleHour] = useState(
		String(readCronPart(policy?.CronExpr, 1) ?? "2"),
	);
	const [scheduleWeekday, setScheduleWeekday] = useState(
		String(readCronPart(policy?.CronExpr, 4) ?? "1"),
	);
	const [scheduleMonthDay, setScheduleMonthDay] = useState(
		String(readCronPart(policy?.CronExpr, 2) ?? "1"),
	);
	const [scheduleIntervalHours, setScheduleIntervalHours] = useState(
		String(readIntervalHours(policy?.CronExpr) ?? "6"),
	);
	const [timezone, setTimezone] = useState(policy?.Timezone ?? "UTC");
	const [retentionCount, setRetentionCount] = useState(
		policy?.RetentionCount ?? 7,
	);
	const [retentionDays, setRetentionDays] = useState(
		policy?.RetentionDays?.toString() ?? "",
	);
	const [maxConcurrent, setMaxConcurrent] = useState(
		policy?.MaxConcurrent ?? 1,
	);
	const [enabled, setEnabled] = useState(policy?.Enabled ?? true);
	const [error, setError] = useState("");

	function updateCron(next: Partial<CronBuilderState>) {
		const state = {
			mode: cronMode,
			minute: scheduleMinute,
			hour: scheduleHour,
			weekday: scheduleWeekday,
			monthDay: scheduleMonthDay,
			intervalHours: scheduleIntervalHours,
			...next,
		};
		setCronMode(state.mode);
		setScheduleMinute(state.minute);
		setScheduleHour(state.hour);
		setScheduleWeekday(state.weekday);
		setScheduleMonthDay(state.monthDay);
		setScheduleIntervalHours(state.intervalHours);
		setCronExpr(buildCronExpression(state));
	}

	async function submit(event: React.FormEvent) {
		event.preventDefault();
		if (!cronExpr.trim()) {
			setError("Cron expression is required");
			return;
		}
		setError("");
		await onSubmit({
			cron_expr: cronExpr.trim(),
			timezone: timezone.trim() || "UTC",
			retention_count: Number(retentionCount) || 7,
			retention_days: retentionDays ? Number(retentionDays) : null,
			max_concurrent: Number(maxConcurrent) || 1,
			enabled,
		});
	}

	return (
		<form className="form-grid" onSubmit={submit}>
			{error ? <div className="notice notice-error">{error}</div> : null}
			<div className="cron-builder">
				<FormField label="Schedule type">
					<SelectInput
						value={cronMode}
						onChange={(event) => {
							const mode = event.target.value as CronMode;
							if (mode === "advanced") {
								setCronMode(mode);
								return;
							}
							updateCron({ mode });
						}}
					>
						<option value="daily">Daily</option>
						<option value="weekly">Weekly</option>
						<option value="monthly">Monthly</option>
						<option value="interval">Every few hours</option>
						<option value="advanced">Advanced cron</option>
					</SelectInput>
				</FormField>
				<CronBuilderFields
					mode={cronMode}
					minute={scheduleMinute}
					hour={scheduleHour}
					weekday={scheduleWeekday}
					monthDay={scheduleMonthDay}
					intervalHours={scheduleIntervalHours}
					onChange={updateCron}
				/>
			</div>
			<div className="cron-expression-row">
				<FormField label="Cron expression">
					<TextInput
						value={cronExpr}
						onChange={(event) => {
							setCronExpr(event.target.value);
							setCronMode("advanced");
						}}
					/>
				</FormField>
				<FormField label="Timezone">
					<SelectInput
						className="timezone-select"
						value={timezone}
						onChange={(event) => setTimezone(event.target.value)}
					>
						{timezoneOptions.map((timezoneOption) => (
							<option key={timezoneOption.value} value={timezoneOption.value}>
								{timezoneOption.label}
							</option>
						))}
						{timezoneOptions.some(
							(option) => option.value === timezone,
						) ? null : (
							<option value={timezone}>{timezone}</option>
						)}
					</SelectInput>
				</FormField>
			</div>
			<div className="grid-3">
				<FormField
					label="Retention count"
					helpText="Maximum number of backups to keep. When the limit is exceeded, older backups can be pruned."
				>
					<TextInput
						type="number"
						min={1}
						value={retentionCount}
						onChange={(event) => setRetentionCount(Number(event.target.value))}
					/>
				</FormField>
				<FormField
					label="Retention days"
					helpText="Maximum backup age in days. Leave it empty if backups should not expire by age."
				>
					<TextInput
						type="number"
						min={1}
						value={retentionDays}
						onChange={(event) => setRetentionDays(event.target.value)}
					/>
				</FormField>
				<FormField
					label="Max concurrent"
					helpText="Maximum number of backups from this schedule that may run at the same time. Use 1 to prevent overlapping runs."
				>
					<TextInput
						type="number"
						min={1}
						value={maxConcurrent}
						onChange={(event) => setMaxConcurrent(Number(event.target.value))}
					/>
				</FormField>
			</div>
			<div className="check-row">
				<CheckboxInput
					id="policy-enabled"
					checked={enabled}
					onChange={(event) => setEnabled(event.target.checked)}
				/>
				<label htmlFor="policy-enabled">Enabled</label>
				<FieldHelp text="When enabled, the scheduler can run this cron policy. Disable it to keep the policy saved without running it." />
			</div>
			<div className="actions">
				{onCancel ? <Button onClick={onCancel}>Cancel</Button> : null}
				<Button variant="primary" type="submit">
					{policy ? "Update policy" : "Create policy"}
				</Button>
			</div>
		</form>
	);
}

function CronBuilderFields({
	mode,
	minute,
	hour,
	weekday,
	monthDay,
	intervalHours: everyHours,
	onChange,
}: CronBuilderState & {
	onChange: (next: Partial<CronBuilderState>) => void;
}) {
	if (mode === "advanced") {
		return null;
	}
	if (mode === "interval") {
		return (
			<div className="grid-3">
				<FormField label="Every">
					<SelectInput
						value={everyHours}
						onChange={(event) =>
							onChange({ intervalHours: event.target.value })
						}
					>
						{intervalHours.map((value) => (
							<option key={value} value={value}>
								{value} hour{value === 1 ? "" : "s"}
							</option>
						))}
					</SelectInput>
				</FormField>
				<FormField label="Minute">
					<MinuteSelect
						value={minute}
						onChange={(value) => onChange({ minute: value })}
					/>
				</FormField>
			</div>
		);
	}
	return (
		<div className="grid-3">
			{mode === "weekly" ? (
				<FormField label="Day">
					<SelectInput
						value={weekday}
						onChange={(event) => onChange({ weekday: event.target.value })}
					>
						{weekDays.map(([value, label]) => (
							<option key={value} value={value}>
								{label}
							</option>
						))}
					</SelectInput>
				</FormField>
			) : null}
			{mode === "monthly" ? (
				<FormField label="Day">
					<SelectInput
						value={monthDay}
						onChange={(event) => onChange({ monthDay: event.target.value })}
					>
						{monthDays.map((value) => (
							<option key={value} value={value}>
								{value}
							</option>
						))}
					</SelectInput>
				</FormField>
			) : null}
			<FormField label="Hour">
				<SelectInput
					value={hour}
					onChange={(event) => onChange({ hour: event.target.value })}
				>
					{hours.map((value) => (
						<option key={value} value={value}>
							{pad(value)}:00
						</option>
					))}
				</SelectInput>
			</FormField>
			<FormField label="Minute">
				<MinuteSelect
					value={minute}
					onChange={(value) => onChange({ minute: value })}
				/>
			</FormField>
		</div>
	);
}

function buildCronExpression(state: CronBuilderState) {
	switch (state.mode) {
		case "daily":
			return `${state.minute} ${state.hour} * * *`;
		case "weekly":
			return `${state.minute} ${state.hour} * * ${state.weekday}`;
		case "monthly":
			return `${state.minute} ${state.hour} ${state.monthDay} * *`;
		case "interval":
			return `${state.minute} */${state.intervalHours} * * *`;
		case "advanced":
			return "";
	}
}

function detectCronMode(expr: string): CronMode {
	const parts = expr.trim().split(/\s+/);
	if (parts.length !== 5) {
		return "advanced";
	}
	if (
		parts[1].startsWith("*/") &&
		parts[2] === "*" &&
		parts[3] === "*" &&
		parts[4] === "*"
	) {
		return "interval";
	}
	if (parts[2] !== "*" && parts[3] === "*" && parts[4] === "*") {
		return "monthly";
	}
	if (parts[2] === "*" && parts[3] === "*" && parts[4] !== "*") {
		return "weekly";
	}
	if (parts[2] === "*" && parts[3] === "*" && parts[4] === "*") {
		return "daily";
	}
	return "advanced";
}

function readCronPart(expr: string | undefined, index: number) {
	const value = expr?.trim().split(/\s+/)[index];
	if (!value || value === "*") {
		return null;
	}
	if (value.startsWith("*/")) {
		return value.slice(2);
	}
	return value;
}

function readIntervalHours(expr: string | undefined) {
	return readCronPart(expr, 1);
}

function MinuteSelect({
	id,
	value,
	onChange,
}: {
	id?: string;
	value: string;
	onChange: (value: string) => void;
}) {
	return (
		<SelectInput
			id={id}
			value={value}
			onChange={(event) => onChange(event.target.value)}
		>
			{minutes.map((minute) => (
				<option key={minute} value={minute}>
					:{pad(minute)}
				</option>
			))}
		</SelectInput>
	);
}

function pad(value: number) {
	return value.toString().padStart(2, "0");
}

function getTimezoneOptions() {
	const supportedValuesOf = (
		Intl as typeof Intl & {
			supportedValuesOf?: (key: "timeZone") => string[];
		}
	).supportedValuesOf;
	const zones = supportedValuesOf?.("timeZone") ?? [
		"America/Santiago",
		"America/New_York",
		"America/Los_Angeles",
		"Europe/Madrid",
	];
	return ["UTC", ...zones.filter((zone) => zone !== "UTC")]
		.map((zone) => ({
			value: zone,
			offsetMinutes: timezoneOffsetMinutes(zone),
			label: `${formatGMTOffset(timezoneOffsetMinutes(zone))} - ${zone}`,
		}))
		.toSorted(
			(left, right) =>
				left.offsetMinutes - right.offsetMinutes ||
				left.value.localeCompare(right.value),
		);
}

function timezoneOffsetMinutes(timezone: string) {
	if (timezone === "UTC") {
		return 0;
	}
	const value =
		new Intl.DateTimeFormat("en", {
			timeZone: timezone,
			timeZoneName: "shortOffset",
		})
			.formatToParts(new Date())
			.find((part) => part.type === "timeZoneName")?.value ?? "GMT";
	const match =
		/^GMT(?:(?<sign>[+-])(?<hours>\d{1,2})(?::(?<minutes>\d{2}))?)?$/.exec(
			value,
		);
	if (!match?.groups?.sign || !match.groups.hours) {
		return 0;
	}
	const direction = match.groups.sign === "-" ? -1 : 1;
	const hoursValue = Number(match.groups.hours);
	const minutesValue = Number(match.groups.minutes ?? "0");
	return direction * (hoursValue * 60 + minutesValue);
}

function formatGMTOffset(offsetMinutes: number) {
	const sign = offsetMinutes < 0 ? "-" : "+";
	const absolute = Math.abs(offsetMinutes);
	const hoursValue = Math.floor(absolute / 60);
	const minutesValue = absolute % 60;
	return `GMT${sign}${pad(hoursValue)}:${pad(minutesValue)}`;
}
