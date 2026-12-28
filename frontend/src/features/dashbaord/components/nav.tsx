import { Link } from "@tanstack/react-router";
import type { ComponentProps, ReactNode } from "react";

import { Logo } from "#frontend/assets/icons/logo";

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

type DashboardProps = ComponentProps<"nav"> & {
  addJobDialog: ReactNode;
  accountPopover: ReactNode;
};

export function DashboardNav({ addJobDialog, accountPopover, className = "" }: DashboardProps) {
  return (
    <nav className={`flex items-center justify-between bg-background p-8 ${className}`}>
      <div className="flex gap-4">
        <Logo />
        <span>Job Tracker</span>
      </div>
      <div className="flex gap-6">
        {linkArray.map(({ to, label }) => (
          <Link to={to} key={to}>
            {label}
          </Link>
        ))}
      </div>
      <div className="flex gap-4">
        {addJobDialog}
        {accountPopover}
      </div>
    </nav>
  );
}
