import { Link } from "@tanstack/react-router";
import type { PropsWithChildren } from "react";

import { LogoutPopover } from "#frontend/features/auth/components/logout-popover";
import { AddJobDialog } from "#frontend/features/job/components/add-job-dialog";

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
      <AddJobDialog />
      <LogoutPopover />
    </nav>
  );
}
