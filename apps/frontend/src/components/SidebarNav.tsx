import { Link } from "@tanstack/react-router";
import { Clock, Folder, Server, Shield } from "lucide-react";

const links = [
	{ to: "/dashboard", label: "Dashboard", icon: Clock },
	{ to: "/projects", label: "Projects", icon: Folder },
	{ to: "/deployments", label: "Deployments", icon: Server },
	{ to: "/settings/sessions", label: "Sessions", icon: Shield },
] as const;

export function SidebarNav() {
	return (
		<nav className="sidebar-nav" aria-label="Primary">
			{links.map(({ to, label, icon: Icon }) => (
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

export function MobileNav() {
	return (
		<nav className="mobile-nav" aria-label="Primary">
			{links.map(({ to, label, icon: Icon }) => (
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
