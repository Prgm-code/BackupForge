import type { ReactNode } from "react";
import type { User } from "../lib/api/types";
import { EmptyState } from "./ui/EmptyState";

export function RoleGate({
	allowed,
	user,
	children,
}: {
	allowed: Array<User["role"]>;
	user: User | null;
	children: ReactNode;
}) {
	if (!user) {
		return null;
	}
	if (!allowed.includes(user.role)) {
		return (
			<section className="panel">
				<EmptyState
					title="Access denied"
					message="Your role does not include access to this area."
				/>
			</section>
		);
	}
	return <>{children}</>;
}
