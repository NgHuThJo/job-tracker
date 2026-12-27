import { Link } from "@tanstack/react-router";
import type { PropsWithChildren } from "react";

const linkArray = [
  {
    to: "/dashboard",
    label: "Board",
  },
  {
    to: "/calendar",
    label: "Calendar",
  },
  {
    to: "/insights",
    label: "Insights",
  },
] as const;

export function DashboardNav() {
  return (
    <nav className="flex-1 bg-background p-8">
      {linkArray.map(({ to, label }) => (
        <Link to={to} key={to}>
          {label}
        </Link>
      ))}
    </nav>
  );
}
