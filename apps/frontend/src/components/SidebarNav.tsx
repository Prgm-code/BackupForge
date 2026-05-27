import { Link } from "@tanstack/react-router";
import { Clock, Folder, KeyRound, Server, Shield, Users } from "lucide-react";
import type { User } from "../lib/api/types";
import { canManageUsers } from "../lib/permissions";

const links = [
	{ to: "/dashboard", label: "Dashboard", icon: Clock, adminOnly: false },
	{ to: "/projects", label: "Projects", icon: Folder, adminOnly: false },
	{ to: "/deployments", label: "Deployments", icon: Server, adminOnly: false },
	{
		to: "/settings/account",
		label: "Account",
		icon: KeyRound,
		adminOnly: false,
	},
	{
		to: "/settings/sessions",
		label: "Sessions",
		icon: Shield,
		adminOnly: false,
	},
	{ to: "/settings/users", label: "Users", icon: Users, adminOnly: true },
] as const;

export function SidebarNav({ user }: { user: User | null }) {
	const visibleLinks = links.filter(
		(link) => !link.adminOnly || canManageUsers(user),
	);
	return (
		<nav className="sidebar-nav" aria-label="Primary">
			{visibleLinks.map(({ to, label, icon: Icon }) => (
				<Link
					key={to}
					to={to}
					className="nav-link"
					activeProps={{ className: "nav-link active" }}
				>
					<Icon size={17} />
					<span>{label}</span>
				</Link>
			))}
		</nav>
	);
}

export function MobileNav({ user }: { user: User | null }) {
	const visibleLinks = links.filter(
		(link) => !link.adminOnly || canManageUsers(user),
	);
	return (
		<nav className="mobile-nav" aria-label="Primary">
			{visibleLinks.map(({ to, label, icon: Icon }) => (
				<Link
					key={to}
					to={to}
					className="mobile-nav-link"
					activeProps={{ className: "mobile-nav-link active" }}
				>
					<Icon size={17} />
					<span>{label}</span>
				</Link>
			))}
		</nav>
	);
}
